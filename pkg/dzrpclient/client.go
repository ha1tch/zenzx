// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrpclient

import (
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

// Client is a DZRP/DZENRP client over one connection. It reads frames on a background goroutine,
// matching each response to the command that is waiting for its sequence number and delivering
// notifications (NTF_PAUSE, NTF_LOG, NTF_MACHINES_CHANGED) on channels. One command is in flight
// at a time, which is how DeZog itself drives a DZRP connection.
type Client struct {
	conn io.ReadWriteCloser

	mu     sync.Mutex
	seq    byte
	respCh chan frame // the reader hands each response here; one in-flight command reads it

	// Pause and Log receive notifications as they arrive. Pause is buffered so a stop that lands
	// between commands is not lost; a caller that does not read it will not block the reader past
	// the buffer. Machines receives NTF_MACHINES_CHANGED.
	Paused   chan PauseEvent
	Log      chan []byte
	Machines chan struct{}

	readErr chan error
}

// PauseEvent is a decoded NTF_PAUSE: why the machine stopped, the address, and the reason text.
type PauseEvent struct {
	Reason byte   // 0 none, 1 manual, 2 breakpoint, 3 watch read, 4 watch write, 255 other
	Addr   uint16 // the breakpoint or watchpoint address; bank is ignored (64K view)
	Text   string // the reason string for reason 255
}

// Break reasons, as NTF_PAUSE reports them.
const (
	BreakNone       byte = 0
	BreakManual     byte = 1
	BreakBreakpoint byte = 2
	BreakWatchRead  byte = 3
	BreakWatchWrite byte = 4
	BreakOther      byte = 255
)

// Dial connects to a DZRP server and starts the client. Close stops it and closes the connection.
func Dial(addr string, timeout time.Duration) (*Client, error) {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return nil, err
	}
	return New(conn), nil
}

// New wraps an existing connection (for a pipe in tests, or a dialled socket).
func New(conn io.ReadWriteCloser) *Client {
	c := &Client{
		conn:     conn,
		respCh:   make(chan frame, 1),
		Paused:   make(chan PauseEvent, 4),
		Log:      make(chan []byte, 4),
		Machines: make(chan struct{}, 4),
		readErr:  make(chan error, 1),
	}
	go c.readLoop()
	return c
}

func (c *Client) Close() error { return c.conn.Close() }

// readLoop reads frames and routes them: notifications (seq 0) to their channels, everything else
// to the one in-flight command via respCh.
func (c *Client) readLoop() {
	for {
		f, err := readFrame(c.conn)
		if err != nil {
			select {
			case c.readErr <- err:
			default:
			}
			return
		}
		if f.seq == 0 {
			switch NtfID(f.id) {
			case NtfPause:
				c.deliverPause(f.payload)
			case NtfLog:
				select {
				case c.Log <- f.payload:
				default:
				}
			case NtfMachinesChanged:
				select {
				case c.Machines <- struct{}{}:
				default:
				}
			}
			continue
		}
		select {
		case c.respCh <- f:
		default: // no command waiting: drop a stray response rather than block the reader
		}
	}
}

func (c *Client) deliverPause(payload []byte) {
	r := reader{b: payload}
	ev := PauseEvent{Reason: r.byte(), Addr: r.word()}
	r.byte() // bank, ignored in the 64K view
	ev.Text = r.cstr()
	select {
	case c.Paused <- ev:
	default:
	}
}

// do sends a command and waits for its response payload. One command is in flight at a time.
func (c *Client) do(cmd CmdID, payload []byte) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Sequence numbers run 1 to 255 and wrap to 1, as DeZog's do; 0 is a notification.
	c.seq++
	if c.seq == 0 {
		c.seq = 1
	}
	seq := c.seq
	if err := writeFrame(c.conn, seq, cmd, payload); err != nil {
		return nil, err
	}
	select {
	case f := <-c.respCh:
		if f.seq != seq {
			return nil, fmt.Errorf("dzrpclient: response seq %d, want %d for command %d", f.seq, seq, cmd)
		}
		return f.payload, nil
	case err := <-c.readErr:
		return nil, fmt.Errorf("dzrpclient: connection ended waiting for command %d: %w", cmd, err)
	case <-time.After(5 * time.Second):
		return nil, fmt.Errorf("dzrpclient: timed out waiting for the response to command %d", cmd)
	}
}

// WaitPause waits for the next NTF_PAUSE up to timeout. It is how a caller learns a CONTINUE
// stopped.
func (c *Client) WaitPause(timeout time.Duration) (PauseEvent, error) {
	select {
	case ev := <-c.Paused:
		return ev, nil
	case <-time.After(timeout):
		return PauseEvent{}, fmt.Errorf("dzrpclient: timed out waiting for NTF_PAUSE")
	}
}

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

// Package dzrptest is a DZRP client that speaks the wire format, for testing a dzrp.Session
// without DeZog. The root package's own tests import it too (it drives a real ZenZX machine over
// a pipe), so it lives in its own package rather than in a _test.go file.
package dzrptest

import (
	"encoding/binary"
	"fmt"
	"io"

	"github.com/ha1tch/zenzx/pkg/dzrp"
)

// Client is one end of a DZRP connection: it sends commands and reads the matching responses, and
// can read an unsolicited notification. It is deliberately minimal -- one in-flight command at a
// time, as DZRP is -- so a test reads like the protocol.
type Client struct {
	conn io.ReadWriter
	seq  byte
}

// New makes a client over conn (one side of a net.Pipe in a test).
func New(conn io.ReadWriter) *Client { return &Client{conn: conn} }

// nextSeq cycles the sequence number through 1-15 (0 is for notifications).
func (c *Client) nextSeq() byte {
	c.seq++
	if c.seq == 0 { // 1 to 255, as DeZog counts; 0 is a notification
		c.seq = 1
	}
	return c.seq
}

// Send writes a command and returns its sequence number.
func (c *Client) Send(id dzrp.CmdID, payload []byte) (byte, error) {
	seq := c.nextSeq()
	// The command length field counts the payload alone, as DeZog sends it (the seq and command-ID
	// bytes follow the length but are not counted). This matches the server's ReadCommand.
	frame := make([]byte, 6+len(payload))
	binary.LittleEndian.PutUint32(frame[:4], uint32(len(payload)))
	frame[4] = seq
	frame[5] = byte(id)
	copy(frame[6:], payload)
	_, err := c.conn.Write(frame)
	return seq, err
}

// Response is a response frame: its sequence number and payload (the bytes after the seq byte).
type Response struct {
	Seq     byte
	Payload []byte
}

// ReadResponse reads one response frame.
func (c *Client) ReadResponse() (Response, error) {
	var lenBuf [4]byte
	if _, err := io.ReadFull(c.conn, lenBuf[:]); err != nil {
		return Response{}, err
	}
	length := binary.LittleEndian.Uint32(lenBuf[:])
	if length < 1 {
		return Response{}, fmt.Errorf("dzrptest: response length %d too small", length)
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(c.conn, body); err != nil {
		return Response{}, err
	}
	return Response{Seq: body[0], Payload: body[1:]}, nil
}

// Notification is a notification frame: its ID and payload.
type Notification struct {
	ID      dzrp.NtfID
	Payload []byte
}

// ReadNotification reads one notification frame (sequence number 0, then an ID byte).
func (c *Client) ReadNotification() (Notification, error) {
	var lenBuf [4]byte
	if _, err := io.ReadFull(c.conn, lenBuf[:]); err != nil {
		return Notification{}, err
	}
	length := binary.LittleEndian.Uint32(lenBuf[:])
	if length < 2 {
		return Notification{}, fmt.Errorf("dzrptest: notification length %d too small", length)
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(c.conn, body); err != nil {
		return Notification{}, err
	}
	if body[0] != 0 {
		return Notification{}, fmt.Errorf("dzrptest: notification seq %d, want 0", body[0])
	}
	return Notification{ID: dzrp.NtfID(body[1]), Payload: body[2:]}, nil
}

// Init sends CMD_INIT with the given client version and reads the response, returning the error
// byte, the responder version, the machine type and the responder name.
func (c *Client) Init(major, minor, patch byte, name string) (errByte byte, ver [3]byte, mt dzrp.MachineType, respName string, err error) {
	payload := append([]byte{major, minor, patch}, append([]byte(name), 0)...)
	seq, err := c.Send(dzrp.CmdInit, payload)
	if err != nil {
		return 0, ver, 0, "", err
	}
	resp, err := c.ReadResponse()
	if err != nil {
		return 0, ver, 0, "", err
	}
	if resp.Seq != seq {
		return 0, ver, 0, "", fmt.Errorf("dzrptest: init response seq %d, want %d", resp.Seq, seq)
	}
	p := resp.Payload
	if len(p) < 5 {
		return 0, ver, 0, "", fmt.Errorf("dzrptest: init response too short (%d bytes)", len(p))
	}
	errByte = p[0]
	ver = [3]byte{p[1], p[2], p[3]}
	mt = dzrp.MachineType(p[4])
	respName = cstr(p[5:])
	return errByte, ver, mt, respName, nil
}

// SupportedCommands sends CMD_GET_SUPPORTED_COMMANDS and returns the set of supported command IDs.
func (c *Client) SupportedCommands() (map[dzrp.CmdID]bool, error) {
	seq, err := c.Send(dzrp.CmdGetSupportedCommands, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.ReadResponse()
	if err != nil {
		return nil, err
	}
	if resp.Seq != seq {
		return nil, fmt.Errorf("dzrptest: supported-commands seq %d, want %d", resp.Seq, seq)
	}
	out := map[dzrp.CmdID]bool{}
	for byteIdx, b := range resp.Payload {
		for bit := 0; bit < 8; bit++ {
			if b&(1<<bit) != 0 {
				out[dzrp.CmdID(byteIdx*8+bit)] = true
			}
		}
	}
	return out, nil
}

// Do sends a command, reads its response, and checks the sequence number matches.
func (c *Client) Do(id dzrp.CmdID, payload []byte) (Response, error) {
	seq, err := c.Send(id, payload)
	if err != nil {
		return Response{}, err
	}
	resp, err := c.ReadResponse()
	if err != nil {
		return Response{}, err
	}
	if resp.Seq != seq {
		return Response{}, fmt.Errorf("dzrptest: response seq %d, want %d for command %d", resp.Seq, seq, id)
	}
	return resp, nil
}

func cstr(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

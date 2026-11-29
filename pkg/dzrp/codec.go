// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

// Package dzrp is the DZRP transport: it lets a DZRP client (DeZog, the VS Code debugger) attach
// to a running machine over a socket, and adds the DZENRP extension (machine list and select,
// introspection) as more DZRP commands discovered through the capability bitfield. The codec and
// the session are here, pure Go over a Machine interface; the listener and the machine binding
// are wired by the front ends. See docs/proposals/dzenrp.md.
package dzrp

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Framing (docs/proposals/dzenrp.md section 1), matching DeZog's own transport exactly:
//
//	Command:      4-byte LE length = len(payload) | seq (1 byte, 1-255) | command ID (1 byte) | payload
//	Response:     4-byte LE length = 1 + len(payload) | seq (1 byte) | payload
//	Notification: 4-byte LE length = 2 + len(payload) | seq = 0 (1 byte) | notification ID (1 byte) | payload
//
// DeZog is asymmetric and this must follow it: on the command it SENDS, the length field counts
// the payload alone (not the seq and command-ID bytes that follow the length) -- see
// dzrptransportremote.ts, where `len = data.length` and the frame is `4 + 2 + len` long. On a frame
// it RECEIVES (our response or notification), its reader takes `expectedLength = recLength + 4` and
// hands `subarray(4, expectedLength)` to receivedMsg, which reads seq (and, when seq is 0, the
// notification ID) from the front -- so a response's length counts seq+payload and a notification's
// counts seq+ID+payload. Getting the command length wrong (counting seq+ID) desynchronises the
// stream after the first frame: it was a bug that no stock DeZog could get past.

// Command is a parsed command frame: its sequence number, its command ID, and its payload (the
// bytes after the ID).
type Command struct {
	Seq     byte
	ID      CmdID
	Payload []byte
}

// maxFrame caps a frame's declared length, so a bad or hostile length cannot make the reader
// allocate without bound. DZRP's largest ordinary payload is a memory read, which DeZog keeps
// well under 64K; 1 MiB is generous and still safe.
const maxFrame = 1 << 20

// ErrClosed is returned by ReadCommand when the connection reached a clean end of input between
// frames (the client closed the socket), as opposed to a short read in the middle of one.
var ErrClosed = errors.New("dzrp: connection closed")

// ReadCommand reads one command frame from r. It returns ErrClosed if the stream ends cleanly
// before a frame begins, and a descriptive error for a malformed or oversized frame.
func ReadCommand(r io.Reader) (Command, error) {
	var lenBuf [4]byte
	if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
		if errors.Is(err, io.EOF) {
			return Command{}, ErrClosed
		}
		return Command{}, err
	}
	length := binary.LittleEndian.Uint32(lenBuf[:])
	if length > maxFrame {
		return Command{}, fmt.Errorf("dzrp: frame length %d exceeds %d", length, maxFrame)
	}
	// The length counts the payload alone (DeZog's send convention). The seq and command-ID bytes
	// follow the length and are read separately, then the payload is `length` bytes.
	hdr := make([]byte, 2+length)
	if _, err := io.ReadFull(r, hdr); err != nil {
		// A short read mid-frame is a real error, not a clean close.
		if errors.Is(err, io.EOF) {
			return Command{}, io.ErrUnexpectedEOF
		}
		return Command{}, err
	}
	return Command{Seq: hdr[0], ID: CmdID(hdr[1]), Payload: hdr[2:]}, nil
}

// WriteResponse writes a response frame: the command's sequence number, echoed whole, followed by
// payload. The sequence number is a full byte: DeZog counts 1 to 255 and wraps to 1
// (getNextSeqNo), and the CSpect DeZog plugin echoes the byte as received. dzenrp.md section 1's
// "1-15, low 4 bits" was wrong, and masking here made every 16th command's response arrive with
// seq 0 -- a notification to DeZog, which then waited for the response for ever: the first live
// session that got past fifteen commands hung on the sixteenth (dezog-server.md 4.1).
func WriteResponse(w io.Writer, seq byte, payload []byte) error {
	return writeFrame(w, 1+len(payload), func(b []byte) {
		b[0] = seq
		copy(b[1:], payload)
	})
}

// WriteNotification writes a notification frame: sequence number 0, the notification ID, then
// payload.
func WriteNotification(w io.Writer, id NtfID, payload []byte) error {
	return writeFrame(w, 2+len(payload), func(b []byte) {
		b[0] = 0
		b[1] = byte(id)
		copy(b[2:], payload)
	})
}

// writeFrame writes the 4-byte little-endian length then a body of bodyLen bytes filled by fill.
// One allocation and one Write, so a frame never reaches the socket in pieces another goroutine
// could interleave with (each connection writes from one goroutine anyway).
func writeFrame(w io.Writer, bodyLen int, fill func([]byte)) error {
	frame := make([]byte, 4+bodyLen)
	binary.LittleEndian.PutUint32(frame[:4], uint32(bodyLen))
	fill(frame[4:])
	_, err := w.Write(frame)
	return err
}

// --- payload builders and readers, little endian as DZRP is ---

// buf accumulates a response payload: append in order, then hand the bytes to WriteResponse.
type buf struct{ b []byte }

func (p *buf) byte(v byte)    { p.b = append(p.b, v) }
func (p *buf) word(v uint16)  { p.b = binary.LittleEndian.AppendUint16(p.b, v) }
func (p *buf) long(v uint32)  { p.b = binary.LittleEndian.AppendUint32(p.b, v) }
func (p *buf) bytes(v []byte) { p.b = append(p.b, v...) }
func (p *buf) str(s string)   { p.b = append(p.b, s...); p.b = append(p.b, 0) } // 0-terminated

// reader walks a request payload. A read past the end returns a zero value and sets err, so a
// caller can read several fields and check err once.
type reader struct {
	b   []byte
	pos int
	err error
}

func (r *reader) byte() byte {
	if r.err != nil || r.pos+1 > len(r.b) {
		r.short()
		return 0
	}
	v := r.b[r.pos]
	r.pos++
	return v
}

func (r *reader) word() uint16 {
	if r.err != nil || r.pos+2 > len(r.b) {
		r.short()
		return 0
	}
	v := binary.LittleEndian.Uint16(r.b[r.pos:])
	r.pos += 2
	return v
}

func (r *reader) long() uint32 {
	if r.err != nil || r.pos+4 > len(r.b) {
		r.short()
		return 0
	}
	v := binary.LittleEndian.Uint32(r.b[r.pos:])
	r.pos += 4
	return v
}

// rest is the remaining bytes (for a trailing data block).
func (r *reader) rest() []byte {
	if r.err != nil {
		return nil
	}
	v := r.b[r.pos:]
	r.pos = len(r.b)
	return v
}

// cstr reads a 0-terminated string from the current position.
func (r *reader) cstr() string {
	if r.err != nil {
		return ""
	}
	for i := r.pos; i < len(r.b); i++ {
		if r.b[i] == 0 {
			s := string(r.b[r.pos:i])
			r.pos = i + 1
			return s
		}
	}
	r.short()
	return ""
}

func (r *reader) short() {
	if r.err == nil {
		r.err = errors.New("dzrp: request payload too short")
	}
}

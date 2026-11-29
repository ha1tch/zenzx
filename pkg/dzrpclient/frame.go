// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

// Package dzrpclient is a Go client for DZRP, the binary debug protocol DeZog speaks, and for the
// DZENRP extension (machine selection and introspection). It is written against the protocol as
// DeZog's own source implements it, independently of any one server: it shares no code with
// ZenZX's DZRP server, so driving a server with it is a real cross-check, not a tautology.
//
// The wire format is a frame of a 4-byte little-endian payload length, a 1-byte sequence number,
// a 1-byte command id, then the payload. A response echoes the command's sequence number; a
// notification has sequence number 0 and a notification id in place of the command id. Multi-byte
// values are little-endian throughout.
package dzrpclient

import (
	"encoding/binary"
	"fmt"
	"io"
)

// maxFrame caps a declared payload length, so a bad or hostile length cannot make the reader
// allocate without bound. 1 MiB is far above any real DZRP frame (a full 64K memory read is the
// largest, and that is chunked).
const maxFrame = 1 << 20

// CmdID is a DZRP command id (the byte after the sequence number in a command frame).
type CmdID byte

const (
	CmdInit                 CmdID = 1
	CmdClose                CmdID = 2
	CmdGetRegisters         CmdID = 3
	CmdSetRegister          CmdID = 4
	CmdWriteBank            CmdID = 5
	CmdContinue             CmdID = 6
	CmdPause                CmdID = 7
	CmdWriteMem             CmdID = 9
	CmdSetSlot              CmdID = 10
	CmdGetNextReg           CmdID = 11
	CmdSetBorder            CmdID = 12
	CmdSetBreakpoints       CmdID = 13
	CmdRestoreMem           CmdID = 14
	CmdLoopback             CmdID = 15
	CmdGetSpritesPalette    CmdID = 16
	CmdGetSpritesClip       CmdID = 17
	CmdGetSprites           CmdID = 18
	CmdGetSpritePatterns    CmdID = 19
	CmdReadPort             CmdID = 20
	CmdWritePort            CmdID = 21
	CmdExecAsm              CmdID = 22
	CmdInterruptOnOff       CmdID = 23
	CmdGetSupportedCommands CmdID = 24
	CmdReadBankMem          CmdID = 25
	CmdWriteBankMem         CmdID = 26
	CmdSetNextRegs          CmdID = 27
	CmdReadMem              CmdID = 8
	CmdReadMemBlocks        CmdID = 28
	CmdEnableBreakOnInt     CmdID = 39
	CmdAddBreakpoint        CmdID = 40
	CmdRemoveBreakpoint     CmdID = 41
	CmdAddWatchpoint        CmdID = 42
	CmdRemoveWatchpoint     CmdID = 43
	CmdReadState            CmdID = 50
	CmdWriteState           CmdID = 51

	// DZENRP extension (docs/proposals/dzenrp.md section 2).
	CmdGetMachines    CmdID = 52
	CmdSelectMachine  CmdID = 53
	CmdGetMachineInfo CmdID = 54
	CmdGetSymbols     CmdID = 55
)

// NtfID is a DZRP notification id (the byte after the zero sequence number in a notification).
type NtfID byte

const (
	NtfPause           NtfID = 1
	NtfLog             NtfID = 2
	NtfMachinesChanged NtfID = 3 // DZENRP extension
)

// frame is one decoded incoming frame: the sequence number (0 for a notification), the id byte
// (the notification id when seq is 0; unused on a response, which carries no id), and the payload.
type frame struct {
	seq     byte
	id      byte
	payload []byte
}

// writeFrame writes a command frame. DeZog's command length field counts the payload alone: the
// seq and command-ID bytes follow the length but are not counted. The server reads it this way.
func writeFrame(w io.Writer, seq byte, cmd CmdID, payload []byte) error {
	buf := make([]byte, 6+len(payload))
	binary.LittleEndian.PutUint32(buf[0:], uint32(len(payload)))
	buf[4] = seq
	buf[5] = byte(cmd)
	copy(buf[6:], payload)
	_, err := w.Write(buf)
	return err
}

// readFrame reads one incoming frame (a response or a notification). On a received frame the
// length counts everything after the 4-byte length field: the seq byte, then for a notification
// (seq 0) the notification ID, then the payload; a response has no ID byte. This is how DeZog's
// own receiver frames the bytes (expectedLength = recLength + 4, then it reads seq and, when seq
// is 0, the notification ID). Returns io.EOF on a clean close before a frame begins.
func readFrame(r io.Reader) (frame, error) {
	var lenBuf [4]byte
	if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
		return frame{}, err
	}
	n := binary.LittleEndian.Uint32(lenBuf[:])
	if n > maxFrame {
		return frame{}, fmt.Errorf("dzrpclient: frame length %d exceeds the %d cap", n, maxFrame)
	}
	if n < 1 {
		return frame{}, fmt.Errorf("dzrpclient: frame length %d too small (want seq at least)", n)
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		return frame{}, err
	}
	seq := body[0]
	if seq == 0 {
		// Notification: seq(0) id payload.
		if n < 2 {
			return frame{}, fmt.Errorf("dzrpclient: notification length %d too small", n)
		}
		return frame{seq: 0, id: body[1], payload: body[2:]}, nil
	}
	// Response: seq payload (no id byte).
	return frame{seq: seq, payload: body[1:]}, nil
}

// --- payload builders and readers, little-endian as DZRP is --------------------------------------

type buf struct{ b []byte }

func (p *buf) byte(v byte)    { p.b = append(p.b, v) }
func (p *buf) word(v uint16)  { p.b = append(p.b, byte(v), byte(v>>8)) }
func (p *buf) long(v uint32)  { p.b = append(p.b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24)) }
func (p *buf) bytes(v []byte) { p.b = append(p.b, v...) }
func (p *buf) str(s string)   { p.b = append(p.b, s...); p.b = append(p.b, 0) } // 0-terminated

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

func (r *reader) rest() []byte {
	if r.err != nil {
		return nil
	}
	v := r.b[r.pos:]
	r.pos = len(r.b)
	return v
}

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

func (r *reader) remaining() int {
	if r.err != nil {
		return 0
	}
	return len(r.b) - r.pos
}

func (r *reader) short() {
	if r.err == nil {
		r.err = io.ErrUnexpectedEOF
	}
}

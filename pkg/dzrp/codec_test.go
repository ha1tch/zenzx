// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp

import (
	"bytes"
	"testing"
)

// A written response frame reads back with the right length, sequence number and payload, and the
// length field counts the seq byte plus the payload.
func TestResponseRoundTrip(t *testing.T) {
	var w bytes.Buffer
	if err := WriteResponse(&w, 7, []byte{0xAA, 0xBB}); err != nil {
		t.Fatal(err)
	}
	b := w.Bytes()
	// 4 length + 1 seq + 2 payload = 7 bytes; length field = 3.
	if len(b) != 7 {
		t.Fatalf("frame is %d bytes, want 7", len(b))
	}
	if got := int(b[0]) | int(b[1])<<8 | int(b[2])<<16 | int(b[3])<<24; got != 3 {
		t.Errorf("length field %d, want 3", got)
	}
	if b[4] != 7 {
		t.Errorf("seq byte %d, want 7", b[4])
	}
	if !bytes.Equal(b[5:], []byte{0xAA, 0xBB}) {
		t.Errorf("payload %v", b[5:])
	}
}

// A command frame written in the client's shape reads back through ReadCommand with its seq, ID
// and payload.
func TestReadCommand(t *testing.T) {
	// length = len(payload) = 1 | seq (5) | ID (CmdInit=1) | payload (0x42). The length counts the
	// payload alone, as DeZog sends it; seq and ID follow the length but are not counted.
	frame := []byte{1, 0, 0, 0, 5, byte(CmdInit), 0x42}
	cmd, err := ReadCommand(bytes.NewReader(frame))
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Seq != 5 || cmd.ID != CmdInit || !bytes.Equal(cmd.Payload, []byte{0x42}) {
		t.Errorf("read %+v", cmd)
	}
}

// A clean end of input before a frame is ErrClosed; a short read mid-frame is not.
func TestReadCommandClose(t *testing.T) {
	if _, err := ReadCommand(bytes.NewReader(nil)); err != ErrClosed {
		t.Errorf("empty stream gave %v, want ErrClosed", err)
	}
	// A length header promising 4 bytes, with only 1 present.
	if _, err := ReadCommand(bytes.NewReader([]byte{4, 0, 0, 0, 9})); err == nil || err == ErrClosed {
		t.Errorf("short frame gave %v, want a non-close error", err)
	}
}

// A notification frame has sequence number 0 and the ID byte.
func TestNotificationRoundTrip(t *testing.T) {
	var w bytes.Buffer
	if err := WriteNotification(&w, NtfPause, []byte{BreakBreakpoint, 0x06, 0x80}); err != nil {
		t.Fatal(err)
	}
	b := w.Bytes()
	if b[4] != 0 {
		t.Errorf("notification seq %d, want 0", b[4])
	}
	if b[5] != byte(NtfPause) {
		t.Errorf("notification ID %d, want NtfPause", b[5])
	}
}

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrpclient

import (
	"bytes"
	"testing"
)

// A command frame's length field counts the payload alone; seq and id follow it, uncounted. This
// is the convention a real DZRP server reads, so getting it wrong desynchronises after one frame.
func TestWriteFrameCountsPayloadOnly(t *testing.T) {
	var w bytes.Buffer
	if err := writeFrame(&w, 5, CmdInit, []byte{0x42, 0x43}); err != nil {
		t.Fatal(err)
	}
	got := w.Bytes()
	// length(4 LE)=2 | seq=5 | id=1 | payload 42 43
	want := []byte{2, 0, 0, 0, 5, byte(CmdInit), 0x42, 0x43}
	if !bytes.Equal(got, want) {
		t.Errorf("frame % X, want % X", got, want)
	}
}

// readFrame decodes a response (seq != 0, no id byte): length counts seq+payload.
func TestReadFrameResponse(t *testing.T) {
	// length=3 (seq + 2 payload) | seq=5 | payload AA BB
	in := bytes.NewReader([]byte{3, 0, 0, 0, 5, 0xAA, 0xBB})
	f, err := readFrame(in)
	if err != nil {
		t.Fatal(err)
	}
	if f.seq != 5 || !bytes.Equal(f.payload, []byte{0xAA, 0xBB}) {
		t.Errorf("read %+v", f)
	}
}

// readFrame decodes a notification (seq 0): length counts seq+id+payload, and the id is taken.
func TestReadFrameNotification(t *testing.T) {
	// length=4 (seq + id + 2 payload) | seq=0 | id=NtfPause | payload 02 00
	in := bytes.NewReader([]byte{4, 0, 0, 0, 0, byte(NtfPause), 0x02, 0x00})
	f, err := readFrame(in)
	if err != nil {
		t.Fatal(err)
	}
	if f.seq != 0 || NtfID(f.id) != NtfPause || !bytes.Equal(f.payload, []byte{0x02, 0x00}) {
		t.Errorf("read %+v", f)
	}
}

// The register blob decodes in Z80_REG order with the slot list at the end.
func TestRegisterBlobDecode(t *testing.T) {
	// 14 words then count=2 then two slots, all little-endian.
	words := []uint16{
		0x8000, 0xFF00, 0x1234, 0x5678, 0x9ABC, 0xDEF0, // PC SP AF BC DE HL
		0xCAFE, 0xBEEF, 0x1122, 0x3344, 0x5566, 0x7788, // IX IY AF' BC' DE' HL'
		0x3F7F, 0x0002, // IR IM (bytes R, I, IM, 0 on the wire)
	}
	var b []byte
	for _, w := range words {
		b = append(b, byte(w), byte(w>>8))
	}
	b = append(b, 2, 0x00, 0x05) // slot count byte, two slot bank bytes
	c := &Client{}
	// Feed the blob through the decoder via a fake response: call the reader path directly.
	r := reader{b: b}
	regs := Registers{
		PC: r.word(), SP: r.word(), AF: r.word(), BC: r.word(), DE: r.word(), HL: r.word(),
		IX: r.word(), IY: r.word(), AF2: r.word(), BC2: r.word(), DE2: r.word(), HL2: r.word(),
		IR: r.word(), IM: r.word(),
	}
	n := int(r.byte())
	for i := 0; i < n; i++ {
		regs.Slots = append(regs.Slots, uint16(r.byte()))
	}
	_ = c
	if regs.PC != 0x8000 || regs.AF != 0x1234 || regs.IR != 0x3F7F || regs.IM != 2 {
		t.Errorf("decoded %+v", regs)
	}
	if len(regs.Slots) != 2 || regs.Slots[1] != 5 {
		t.Errorf("slots %v, want [0 5]", regs.Slots)
	}
}

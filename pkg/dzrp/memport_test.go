// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp_test

import (
	"bytes"
	"testing"

	"github.com/ha1tch/zenzx/pkg/dzrp"
)

// --- CMD_READ_MEM_BLOCKS / CMD_WRITE_MEM ------------------------------------

// A WRITE_MEM then a READ_MEM_BLOCKS of the same range round-trips the bytes. WRITE_MEM's payload
// is reserved(1) addr(2) data; READ_MEM_BLOCKS's is respLen(4) then addr(2) size(2) per block.
func TestWriteThenReadMem(t *testing.T) {
	m := &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}
	c, _ := serve(t, m, nil, true)

	data := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	writePayload := append(append([]byte{0}, word(0x8000)...), data...)
	if _, err := c.Do(dzrp.CmdWriteMem, writePayload); err != nil {
		t.Fatal(err)
	}

	readPayload := append([]byte{0, 0, 0, 0}, append(word(0x8000), word(uint16(len(data)))...)...)
	resp, err := c.Do(dzrp.CmdReadMemBlocks, readPayload)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(resp.Payload, data) {
		t.Errorf("read back %X, want %X", resp.Payload, data)
	}
}

// READ_MEM_BLOCKS concatenates several blocks in request order. The machine's own memory backs it,
// so two writes at different addresses come back in the order the blocks are listed.
func TestReadMemBlocksConcatenatesInOrder(t *testing.T) {
	m := &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}
	c, _ := serve(t, m, nil, true)

	c.Do(dzrp.CmdWriteMem, []byte{0, 0x00, 0x40, 0x01, 0x02}) // 0x4000: 01 02
	c.Do(dzrp.CmdWriteMem, []byte{0, 0x00, 0xC0, 0x03, 0x04}) // 0xC000: 03 04

	// respLen(4) then two blocks: (0x4000,2) (0xC000,2)
	payload := []byte{0, 0, 0, 0, 0x00, 0x40, 2, 0, 0x00, 0xC0, 2, 0}
	resp, err := c.Do(dzrp.CmdReadMemBlocks, payload)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0x01, 0x02, 0x03, 0x04}
	if !bytes.Equal(resp.Payload, want) {
		t.Errorf("blocks read %X, want %X", resp.Payload, want)
	}
}

// ReadMem wraps at 0xFFFF as the CPU does: a block that runs off the top reads from 0x0000.
func TestReadMemWrapsAtTop(t *testing.T) {
	m := &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}
	c, _ := serve(t, m, nil, true)
	c.Do(dzrp.CmdWriteMem, []byte{0, 0xFF, 0xFF, 0xAA}) // 0xFFFF = AA
	c.Do(dzrp.CmdWriteMem, []byte{0, 0x00, 0x00, 0xBB}) // 0x0000 = BB

	payload := []byte{0, 0, 0, 0, 0xFF, 0xFF, 2, 0} // read 2 from 0xFFFF: AA then (wrap) BB
	resp, err := c.Do(dzrp.CmdReadMemBlocks, payload)
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{0xAA, 0xBB}; !bytes.Equal(resp.Payload, want) {
		t.Errorf("wrap read %X, want %X", resp.Payload, want)
	}
}

// --- CMD_READ_PORT / CMD_WRITE_PORT -----------------------------------------

// WRITE_PORT then READ_PORT of the same port round-trips the value. WRITE_PORT is port(2) value(1);
// READ_PORT is port(2) in, value(1) out.
func TestWriteThenReadPort(t *testing.T) {
	m := &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}
	c, _ := serve(t, m, nil, true)

	if _, err := c.Do(dzrp.CmdWritePort, []byte{0xFD, 0x7F, 0x10}); err != nil { // port 0x7FFD = 0x10
		t.Fatal(err)
	}
	resp, err := c.Do(dzrp.CmdReadPort, word(0x7FFD))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Payload) != 1 || resp.Payload[0] != 0x10 {
		t.Errorf("read port = %X, want [10]", resp.Payload)
	}
}

// --- CMD_READ_STATE / CMD_WRITE_STATE ---------------------------------------

// READ_STATE returns a blob; WRITE_STATE of that same blob restores the state it captured. The
// fake encodes PC into its blob, so changing PC between read and restore proves the round trip.
func TestStateRoundTrip(t *testing.T) {
	m := &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}
	c, _ := serve(t, m, nil, true)

	c.Do(dzrp.CmdSetRegister, append([]byte{0}, word(0x1234)...)) // PC = 0x1234
	saved, err := c.Do(dzrp.CmdReadState, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Payload) == 0 {
		t.Fatal("READ_STATE returned an empty blob")
	}

	c.Do(dzrp.CmdSetRegister, append([]byte{0}, word(0x9999)...)) // PC = 0x9999
	if _, err := c.Do(dzrp.CmdWriteState, saved.Payload); err != nil {
		t.Fatal(err)
	}
	resp, _ := c.Do(dzrp.CmdGetRegisters, nil)
	if got := le2(resp.Payload, 0); got != 0x1234 {
		t.Errorf("after WRITE_STATE, PC = 0x%04X, want 0x1234 (restored)", got)
	}
}

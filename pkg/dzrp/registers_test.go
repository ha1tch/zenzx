// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp_test

import (
	"encoding/binary"
	"testing"

	"github.com/ha1tch/zenzx/pkg/debug"
	"github.com/ha1tch/zenzx/pkg/dzrp"
)

// le2 / le reads the nth little-endian word / builds a word payload, for readable tests.
func le2(b []byte, i int) uint16 { return binary.LittleEndian.Uint16(b[i:]) }

func word(v uint16) []byte { return []byte{byte(v), byte(v >> 8)} }

// --- CMD_GET_REGISTERS -------------------------------------------------------

// GET_REGISTERS returns the 12 register pairs as words, bytes R, I, IM, 0, then a slot-count byte
// and one byte per slot -- the layout DeZog's decoder reads (byte 28 = count, 29.. = slots) and the
// CSpect DeZog plugin and dezogif write. The IR and IM words land R, I, IM, 0 in bytes 24-27.
func TestGetRegistersBlobLayout(t *testing.T) {
	m := &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}
	m.regs = debug.Regs{
		A: 0x12, F: 0x34, B: 0x56, C: 0x78, D: 0x9A, E: 0xBC, H: 0xDE, L: 0xF0,
		Ap: 0x11, Fp: 0x22, Bp: 0x33, Cp: 0x44, Dp: 0x55, Ep: 0x66, Hp: 0x77, Lp: 0x88,
		IXH: 0xCA, IXL: 0xFE, IYH: 0xBE, IYL: 0xEF,
		I: 0x3F, R: 0x7F,
		SP: 0xFF00, PC: 0x8000,
		IM: 2,
	}
	c, _ := serve(t, m, nil, true)

	resp, err := c.Do(dzrp.CmdGetRegisters, nil)
	if err != nil {
		t.Fatal(err)
	}
	p := resp.Payload
	// 14 register words + 1 count byte + 2 slot bytes (48K) = 31 bytes; the plugin's Next blob is
	// 29 + 8 the same way.
	if len(p) != 31 {
		t.Fatalf("blob length %d bytes, want 31", len(p))
	}
	checks := []struct {
		idx  int
		want uint16
		name string
	}{
		{0, 0x8000, "PC"},
		{1, 0xFF00, "SP"},
		{2, 0x1234, "AF"},
		{3, 0x5678, "BC"},
		{4, 0x9ABC, "DE"},
		{5, 0xDEF0, "HL"},
		{6, 0xCAFE, "IX"},
		{7, 0xBEEF, "IY"},
		{8, 0x1122, "AF'"},
		{9, 0x3344, "BC'"},
		{10, 0x5566, "DE'"},
		{11, 0x7788, "HL'"},
		{12, 0x3F7F, "IR"},
		{13, 2, "IM"},
	}
	for _, ch := range checks {
		if got := le2(p, ch.idx*2); got != ch.want {
			t.Errorf("word %d (%s) = 0x%04X, want 0x%04X", ch.idx, ch.name, got, ch.want)
		}
	}
	if p[24] != 0x7F || p[25] != 0x3F || p[26] != 2 || p[27] != 0 {
		t.Errorf("bytes 24-27 = % X, want R 7F, I 3F, IM 02, reserved 00", p[24:28])
	}
	if p[28] != 2 {
		t.Errorf("slot count byte %d, want 2 (48K)", p[28])
	}
}

// The slot count and bank numbering per machine type are DeZog's bank indexes in its model for
// the type (slots.go). A wrong count or numbering breaks DeZog's long-address stepping silently,
// so each type is asserted against those constants.
func TestGetRegistersSlotsPerType(t *testing.T) {
	cases := []struct {
		typ   dzrp.MachineType
		slots []uint16
	}{
		{dzrp.MachineZX16K, []uint16{0, 1}},
		{dzrp.MachineZX48K, []uint16{0, 1}},
		{dzrp.MachineZX128K, []uint16{8, 5, 2, 0}},
		{dzrp.MachineZXNext, []uint16{254, 255, 10, 11, 4, 5, 0, 1}},
	}
	for _, tc := range cases {
		m := &fakeMachine{typ: tc.typ, name: "ZenZX"}
		c, _ := serve(t, m, nil, true)
		resp, err := c.Do(dzrp.CmdGetRegisters, nil)
		if err != nil {
			t.Fatalf("type %d: %v", tc.typ, err)
		}
		p := resp.Payload
		n := int(p[28])
		if n != len(tc.slots) {
			t.Errorf("type %d: slot count %d, want %d", tc.typ, n, len(tc.slots))
			continue
		}
		if len(p) != 29+n {
			t.Errorf("type %d: blob %d bytes, want %d (29 + one byte per slot)", tc.typ, len(p), 29+n)
		}
		for i, want := range tc.slots {
			if got := uint16(p[29+i]); got != want {
				t.Errorf("type %d: slot %d bank = %d, want %d", tc.typ, i, got, want)
			}
		}
	}
}

// --- CMD_SET_REGISTER --------------------------------------------------------

// Every one of the 36 DZRP register numbers sets the register the table names, read back through
// GET_REGISTERS. IR (12) is read-only and is not set here (I=35 and R=34 set it); the other 35 are
// each exercised. This is the guard that the facade has a name for every number.
func TestSetRegisterEveryNumber(t *testing.T) {
	// want[regWordIdx] after setting: we set a distinct value per number, then read the blob and
	// check the affected word. Byte registers pack into their pair's word.
	type step struct {
		num      byte
		val      uint16
		wordIdx  int    // which GET_REGISTERS word reflects it
		wantWord uint16 // expected value of that word after this set (with others still zero)
		label    string
	}
	// Pairs (set whole word).
	pairs := []step{
		{0, 0x1111, 0, 0x1111, "PC"},
		{1, 0x2222, 1, 0x2222, "SP"},
		{2, 0x3344, 2, 0x3344, "AF"},
		{3, 0x5566, 3, 0x5566, "BC"},
		{4, 0x7788, 4, 0x7788, "DE"},
		{5, 0x99AA, 5, 0x99AA, "HL"},
		{6, 0xBBCC, 6, 0xBBCC, "IX"},
		{7, 0xDDEE, 7, 0xDDEE, "IY"},
		{8, 0x1020, 8, 0x1020, "AF'"},
		{9, 0x3040, 9, 0x3040, "BC'"},
		{10, 0x5060, 10, 0x5060, "DE'"},
		{11, 0x7080, 11, 0x7080, "HL'"},
		{13, 1, 13, 1, "IM"},
	}
	for _, s := range pairs {
		m := &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}
		c, _ := serve(t, m, nil, true)
		if _, err := c.Do(dzrp.CmdSetRegister, append([]byte{s.num}, word(s.val)...)); err != nil {
			t.Fatalf("%s: %v", s.label, err)
		}
		resp, _ := c.Do(dzrp.CmdGetRegisters, nil)
		if got := le2(resp.Payload, s.wordIdx*2); got != s.wantWord {
			t.Errorf("set #%d (%s)=0x%04X: word %d = 0x%04X, want 0x%04X", s.num, s.label, s.val, s.wordIdx, got, s.wantWord)
		}
	}

	// Single bytes: set the low or high half, read the pair word. value's low byte is used.
	// hi=true means the byte sits in the high half of its pair word.
	bytes := []struct {
		num   byte
		hi    bool
		word  int
		label string
	}{
		{15, true, 2, "A"}, {14, false, 2, "F"},
		{17, true, 3, "B"}, {16, false, 3, "C"},
		{19, true, 4, "D"}, {18, false, 4, "E"},
		{21, true, 5, "H"}, {20, false, 5, "L"},
		{23, true, 6, "IXH"}, {22, false, 6, "IXL"},
		{25, true, 7, "IYH"}, {24, false, 7, "IYL"},
		{27, true, 8, "A'"}, {26, false, 8, "F'"},
		{29, true, 9, "B'"}, {28, false, 9, "C'"},
		{31, true, 10, "D'"}, {30, false, 10, "E'"},
		{33, true, 11, "H'"}, {32, false, 11, "L'"},
	}
	for _, b := range bytes {
		m := &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}
		c, _ := serve(t, m, nil, true)
		if _, err := c.Do(dzrp.CmdSetRegister, append([]byte{b.num}, word(0x00A5)...)); err != nil {
			t.Fatalf("%s: %v", b.label, err)
		}
		resp, _ := c.Do(dzrp.CmdGetRegisters, nil)
		got := le2(resp.Payload, b.word*2)
		var want uint16 = 0xA5
		if b.hi {
			want = 0xA5 << 8
		}
		if got != want {
			t.Errorf("set #%d (%s): word %d = 0x%04X, want 0x%04X", b.num, b.label, b.word, got, want)
		}
	}

	// I (35) and R (34) land in the IR word (12): I high, R low.
	m := &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}
	c, _ := serve(t, m, nil, true)
	c.Do(dzrp.CmdSetRegister, append([]byte{35}, word(0x3F)...)) // I
	c.Do(dzrp.CmdSetRegister, append([]byte{34}, word(0x7E)...)) // R
	resp, _ := c.Do(dzrp.CmdGetRegisters, nil)
	if got := le2(resp.Payload, 12*2); got != 0x3F7E {
		t.Errorf("I/R: IR word = 0x%04X, want 0x3F7E", got)
	}
}

// An unknown register number is a no-op, acknowledged with an empty reply (DeZog expects an ack).
func TestSetRegisterUnknownNumberIsNoop(t *testing.T) {
	m := &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}
	c, _ := serve(t, m, nil, true)
	resp, err := c.Do(dzrp.CmdSetRegister, append([]byte{200}, word(0xFFFF)...))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Payload) != 0 {
		t.Errorf("reply payload %d bytes, want empty ack", len(resp.Payload))
	}
}

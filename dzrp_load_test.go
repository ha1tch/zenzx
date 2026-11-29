// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"bytes"
	"net"
	"os"
	"testing"
	"time"

	"github.com/ha1tch/zenzx/pkg/dzrp"
	"github.com/ha1tch/zenzx/pkg/dzrpclient"
)

// DeZog's `load:` of a 48K .sna, replayed command by command against a real 48K (the sequence
// DeZog 3.7.4's loadBinSna sends, read from its source): WRITE_BANK for the two halves of banks
// 5, 2 and 0 (pages 10 11 4 5 0 1), SET_SLOT for the eight slots, SET_BORDER, the registers, and
// INTERRUPT_ON_OFF. Afterwards the CPU's 64K view holds the banks at 0x4000, 0x8000 and 0xC000,
// PC and SP are set, the border is the colour and interrupts are on.
func TestAdapterLoadsLikeDeZogSna48K(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	c := serveAdapter(t, zx, nil, true)

	fill := func(v byte) []byte { return bytes.Repeat([]byte{v}, 8192) }
	for _, p := range []struct {
		page byte
		v    byte
	}{{10, 0x51}, {11, 0x52}, {4, 0x21}, {5, 0x22}, {0, 0x01}, {1, 0x02}} {
		resp, err := c.Do(dzrp.CmdWriteBank, append([]byte{p.page}, fill(p.v)...))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(resp.Payload, []byte{0, 0}) {
			t.Fatalf("WRITE_BANK page %d replied % X, want 00 00", p.page, resp.Payload)
		}
	}
	for slot, bank := range []byte{254, 255, 10, 11, 4, 5, 0, 1} {
		resp, err := c.Do(dzrp.CmdSetSlot, []byte{byte(slot), bank})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(resp.Payload, []byte{0}) {
			t.Fatalf("SET_SLOT %d=%d replied % X, want 00", slot, bank, resp.Payload)
		}
	}
	if _, err := c.Do(dzrp.CmdSetBorder, []byte{3}); err != nil {
		t.Fatal(err)
	}
	// SET_REGISTER: number(1) value(2). PC = 0 and SP = 1 in DeZog's numbering.
	if _, err := c.Do(dzrp.CmdSetRegister, []byte{0, 0x34, 0x82}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Do(dzrp.CmdSetRegister, []byte{1, 0x00, 0xFF}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Do(dzrp.CmdInterruptOnOff, []byte{1}); err != nil {
		t.Fatal(err)
	}

	// The 64K view: bank 5 at 0x4000, bank 2 at 0x8000, bank 0 at 0xC000, each half in place.
	for _, w := range []struct {
		addr uint16
		v    byte
	}{{0x4000, 0x51}, {0x5FFF, 0x51}, {0x6000, 0x52}, {0x7FFF, 0x52}, {0x8000, 0x21}, {0xA000, 0x22},
		{0xC000, 0x01}, {0xE000, 0x02}, {0xFFFF, 0x02}} {
		if got := zx.memory.Read(w.addr); got != w.v {
			t.Errorf("memory at 0x%04X = 0x%02X, want 0x%02X", w.addr, got, w.v)
		}
	}
	regs := zx.Engine().Regs()
	if regs.PC != 0x8234 || regs.SP != 0xFF00 {
		t.Errorf("PC 0x%04X SP 0x%04X, want 0x8234 0xFF00", regs.PC, regs.SP)
	}
	if zx.io.borderColor != 3 {
		t.Errorf("border %d, want 3", zx.io.borderColor)
	}
	if !zx.cpu.IFF1 || !zx.cpu.IFF2 {
		t.Errorf("IFF1 %v IFF2 %v, want both on", zx.cpu.IFF1, zx.cpu.IFF2)
	}

	// A slot a 48K cannot page is refused, not silently accepted.
	resp, err := c.Do(dzrp.CmdSetSlot, []byte{6, 14})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(resp.Payload, []byte{dzrp.ErrGeneral}) {
		t.Errorf("SET_SLOT 6=14 on a 48K replied % X, want 01", resp.Payload)
	}
}

// WRITE_BANK pages 254 and 255 are the ROM halves: they land in ROM 0, where the CPU's own write
// path would have dropped them, and read back through the 64K view.
func TestAdapterWriteBankROMPages(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	c := serveAdapter(t, zx, nil, true)
	for _, p := range []struct {
		page byte
		v    byte
	}{{254, 0xE1}, {255, 0xE2}} {
		resp, err := c.Do(dzrp.CmdWriteBank, append([]byte{p.page}, bytes.Repeat([]byte{p.v}, 8192)...))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(resp.Payload, []byte{0, 0}) {
			t.Fatalf("WRITE_BANK page %d replied % X, want 00 00", p.page, resp.Payload)
		}
	}
	if got := zx.memory.Read(0x0000); got != 0xE1 {
		t.Errorf("ROM at 0x0000 = 0x%02X, want 0xE1", got)
	}
	if got := zx.memory.Read(0x3FFF); got != 0xE2 {
		t.Errorf("ROM at 0x3FFF = 0x%02X, want 0xE2", got)
	}
}

// A real 48K .sna, loaded the way DeZog's `load:` does it -- parsed on the client and sent as the
// WRITE_BANK/SET_SLOT/SET_BORDER/SET_REGISTER/INTERRUPT_ON_OFF sequence through the Go client --
// ends in the same machine state as ZenZX's own LoadSNA of the same file: every RAM byte, every
// register pair, IFF and the border.
func TestAdapterLoadSnaMatchesNativeLoad(t *testing.T) {
	const path = "testdata/snapshots/z88dk_zx48.sna"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skip("fixture missing:", err)
	}
	if len(data) != 27+49152 {
		t.Fatalf("%s is %d bytes, want a 48K .sna (49179)", path, len(data))
	}
	native := NewZenZX(AudioBackendOto)
	if err := native.LoadSNA(path); err != nil {
		t.Fatal(err)
	}

	zx := NewZenZX(AudioBackendOto)
	a, b := net.Pipe()
	go func() { _ = dzrp.NewSession(a, zx.DZRPMachine(), nil, true).Serve() }()
	t.Cleanup(func() { b.Close(); a.Close() })
	c := dzrpclient.New(b)

	// The 48K .sna header, as DeZog's parser reads it.
	h := data[:27]
	le := func(i int) uint16 { return uint16(h[i]) | uint16(h[i+1])<<8 }
	ram := data[27:]
	sp := le(23)
	pc := uint16(ram[sp-0x4000]) | uint16(ram[sp-0x4000+1])<<8 // popped off the stack
	sp += 2
	// Banks 5, 2, 0 are the file's three 16K blocks, in that order; page index 2*bank + half.
	for i, bank := range []byte{5, 2, 0} {
		block := ram[i*16384 : (i+1)*16384]
		if err := c.WriteBank(2*bank, block[:8192]); err != nil {
			t.Fatal(err)
		}
		if err := c.WriteBank(2*bank+1, block[8192:]); err != nil {
			t.Fatal(err)
		}
	}
	for slot, bank := range []byte{254, 255, 10, 11, 4, 5, 0, 1} {
		if e, err := c.SetSlot(byte(slot), bank); err != nil || e != 0 {
			t.Fatalf("SET_SLOT %d=%d: err %v, error byte %d", slot, bank, err, e)
		}
	}
	if err := c.SetBorder(h[26]); err != nil {
		t.Fatal(err)
	}
	for _, r := range []struct {
		num byte
		val uint16
	}{{0, pc}, {1, sp}, {2, le(21)}, {3, le(13)}, {4, le(11)}, {5, le(9)}, {6, le(17)}, {7, le(15)},
		{8, le(7)}, {9, le(5)}, {10, le(3)}, {11, le(1)}, {34, uint16(h[20])}, {35, uint16(h[0])}, {13, uint16(h[25])}} {
		if err := c.SetRegister(r.num, r.val); err != nil {
			t.Fatalf("SET_REGISTER %d: %v", r.num, err)
		}
	}
	if err := c.InterruptOnOff(h[19]&4 != 0); err != nil {
		t.Fatal(err)
	}

	for addr := 0x4000; addr <= 0xFFFF; addr++ {
		if got, want := zx.memory.Read(uint16(addr)), native.memory.Read(uint16(addr)); got != want {
			t.Fatalf("memory at 0x%04X = 0x%02X, native load has 0x%02X", addr, got, want)
		}
	}
	got, want := zx.Engine().Regs(), native.Engine().Regs()
	if got != want {
		t.Errorf("registers differ:\n  dezog  %+v\n  native %+v", got, want)
	}
	if zx.cpu.IFF1 != native.cpu.IFF1 || zx.cpu.IFF2 != native.cpu.IFF2 {
		t.Errorf("IFF1/IFF2 %v/%v, native %v/%v", zx.cpu.IFF1, zx.cpu.IFF2, native.cpu.IFF1, native.cpu.IFF2)
	}
	if zx.io.borderColor != native.io.borderColor {
		t.Errorf("border %d, native %d", zx.io.borderColor, native.io.borderColor)
	}
}

// A program under a remote debugger's CONTINUE runs in the machine's own frames, so it gets its
// interrupts: EI; HALT; <breakpoint> only reaches the breakpoint when the frame interrupt wakes
// the HALT and the ROM's handler returns -- which the engine's CPU-only loop never did (a HALT
// idled there for ever, and a game waiting on the interrupt hung under DeZog).
func TestAdapterContinueDeliversInterrupts(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	rom48, err := resolveROMBytes("48.rom", "./rom")
	if err != nil {
		t.Fatal(err)
	}
	if err := zx.LoadROMBytes(rom48); err != nil { // the handler at 0x38 is the ROM's
		t.Fatal(err)
	}
	// 0x8000: LD SP,0x8100; EI; HALT; JP 0x8003. The 48K ROM's IM1 handler at 0x38 returns to
	// 0x8005, the instruction after the HALT (a stack is needed for the handler's return).
	bin := t.TempDir() + "/halt.bin"
	if err := os.WriteFile(bin, []byte{0x31, 0x00, 0x81, 0xFB, 0x76, 0xC3, 0x03, 0x80}, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := zx.LoadBIN(bin, 0x8000, 0x8000); err != nil {
		t.Fatal(err)
	}
	zx.cpu.IM = 1
	a, b := net.Pipe()
	go func() { _ = dzrp.NewSession(a, zx.DZRPMachine(), nil, true).Serve() }()
	t.Cleanup(func() { b.Close(); a.Close() })
	c := dzrpclient.New(b)
	if _, err := c.Init(2, 2, 0, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.AddBreakpoint(0x8005, ""); err != nil {
		t.Fatal(err)
	}
	if err := c.Continue(0, 0, 0); err != nil {
		t.Fatal(err)
	}
	ev, err := c.WaitPause(3 * time.Second)
	if err != nil {
		t.Fatalf("no stop after the HALT: the interrupt never came: %v", err)
	}
	if ev.Reason != dzrp.BreakBreakpoint || ev.Addr != 0x8005 {
		t.Errorf("stopped with reason %d at 0x%04X, want breakpoint at 0x8005 (after the HALT)", ev.Reason, ev.Addr)
	}
	// The ROM's handler ran between the HALT and the stop (the frame interrupt is asserted at
	// the top of the frame, so it is taken in the first frame): far more cycles than EI and HALT.
	if zx.cpu.Cycles < 500 {
		t.Errorf("only %d cycles ran before the stop: the interrupt handler did not run", zx.cpu.Cycles)
	}
}

// SET_REGISTER 2 (AF) reaches the real CPU: the facade had every pair but AF, so DeZog's AF edits
// and the AF of every loaded snapshot were silently dropped (found by the .sna parity test).
func TestAdapterSetRegisterAF(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	c := serveAdapter(t, zx, nil, true)
	if _, err := c.Do(dzrp.CmdSetRegister, []byte{2, 0x54, 0x12}); err != nil {
		t.Fatal(err)
	}
	if r := zx.Engine().Regs(); r.A != 0x12 || r.F != 0x54 {
		t.Errorf("A=0x%02X F=0x%02X after SET_REGISTER AF=0x1254, want A=12 F=54", r.A, r.F)
	}
}

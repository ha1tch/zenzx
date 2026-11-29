// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp_test

import (
	"testing"
	"time"

	"github.com/ha1tch/zendis/pkg/disasm"
	"github.com/ha1tch/zenzx/pkg/debug"
	"github.com/ha1tch/zenzx/pkg/dzrp"
	"github.com/ha1tch/zenzx/pkg/dzrp/dzrptest"
)

// tinyCPU is a minimal debug.MachineView over 64K of memory, decoding just the opcodes the
// execution tests need: NOP (0x00), LD A,n (0x3E), LD (nn),A (0x32), JP nn (0xC3), HALT (0x76).
// It is the backing the engine runs, so RunFrame, breakpoints and watch-on-write are exercised
// against a real engine rather than a stub.
type tinyCPU struct {
	mem    [0x10000]byte
	pc     uint16
	a      uint8
	cycles uint64
	halted bool
}

func (c *tinyCPU) Regs() debug.Regs {
	return debug.Regs{A: c.a, PC: c.pc, Cycles: c.cycles, Halted: c.halted}
}
func (c *tinyCPU) PC() uint16     { return c.pc }
func (c *tinyCPU) SetPC(a uint16) { c.pc = a }
func (c *tinyCPU) Halted() bool   { return c.halted }
func (c *tinyCPU) ReadMem(a uint16, n int) []byte {
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		out[i] = c.mem[(int(a)+i)&0xFFFF]
	}
	return out
}
func (c *tinyCPU) WriteMem(a uint16, d []byte) {
	for i, b := range d {
		c.mem[(int(a)+i)&0xFFFF] = b
	}
}
func (c *tinyCPU) SetReg(name string, v uint16) bool {
	switch name {
	case "A":
		c.a = uint8(v)
	case "PC":
		c.pc = v
	default:
		return false
	}
	return true
}
func (c *tinyCPU) Step() int {
	op := c.mem[c.pc]
	switch op {
	case 0x3E: // LD A,n
		c.a = c.mem[c.pc+1]
		c.pc += 2
		c.cycles += 7
		return 7
	case 0x32: // LD (nn),A
		addr := uint16(c.mem[c.pc+1]) | uint16(c.mem[c.pc+2])<<8
		c.mem[addr] = c.a
		c.pc += 3
		c.cycles += 13
		return 13
	case 0xC3: // JP nn
		c.pc = uint16(c.mem[c.pc+1]) | uint16(c.mem[c.pc+2])<<8
		c.cycles += 10
		return 10
	case 0x76: // HALT
		c.halted = true
		c.cycles += 4
		return 4
	default: // NOP and anything else
		c.pc++
		c.cycles += 4
		return 4
	}
}

// execMachine is a dzrp.Machine backed by a real engine over a tinyCPU. frameCycles is small so a
// RunFrame reaches its budget quickly in tests.
type execMachine struct {
	typ         dzrp.MachineType
	cpu         *tinyCPU
	eng         *debug.Engine
	frameCycles int
}

func newExecMachine(prog []byte, at uint16) *execMachine {
	cpu := &tinyCPU{}
	for i, b := range prog {
		cpu.mem[int(at)+i] = b
	}
	cpu.pc = at
	return &execMachine{
		typ:         dzrp.MachineZX48K,
		cpu:         cpu,
		eng:         debug.NewEngine(cpu, debug.NewSymbols(), disasm.TargetZ80),
		frameCycles: 1000,
	}
}

func (m *execMachine) Type() dzrp.MachineType         { return m.typ }
func (m *execMachine) ProgramName() string            { return "ZenZX exec test" }
func (m *execMachine) Regs() debug.Regs               { return m.eng.Regs() }
func (m *execMachine) SetReg(n string, v uint16) bool { return m.eng.SetReg(n, v) }
func (m *execMachine) ReadMem(a uint16, n int) []byte { return m.eng.ReadMem(a, n) }
func (m *execMachine) WriteMem(a uint16, d []byte)    { m.eng.WriteMem(a, d) }
func (m *execMachine) ReadPort(p uint16) uint8        { return 0 }
func (m *execMachine) WritePort(p uint16, v uint8)    {}
func (m *execMachine) SnapshotBytes() ([]byte, error) { return nil, nil }
func (m *execMachine) RestoreBytes([]byte) error      { return nil }
func (m *execMachine) Engine() *debug.Engine          { return m.eng }
func (m *execMachine) CyclesPerFrame() int            { return m.frameCycles }

// readPause reads one NTF_PAUSE notification, failing if it does not arrive promptly. It returns
// the reason number, the break address and the bank byte (the bank of the address's slot plus
// one, as DeZog's long addresses count; 0 for a manual pause).
func readPause(t *testing.T, c *dzrptest.Client) (byte, uint16, byte) {
	t.Helper()
	type res struct {
		n dzrptest.Notification
		e error
	}
	ch := make(chan res, 1)
	go func() {
		n, e := c.ReadNotification()
		ch <- res{n, e}
	}()
	select {
	case r := <-ch:
		if r.e != nil {
			t.Fatalf("reading NTF_PAUSE: %v", r.e)
		}
		if r.n.ID != dzrp.NtfPause {
			t.Fatalf("notification id %d, want NTF_PAUSE", r.n.ID)
		}
		p := r.n.Payload
		if len(p) < 4 {
			t.Fatalf("NTF_PAUSE payload %d bytes, want >=4", len(p))
		}
		return p[0], le2(p, 1), p[3]
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for NTF_PAUSE")
		return 0, 0, 0
	}
}

// --- CMD_CONTINUE stops on a breakpoint and reports it via NTF_PAUSE ----------

// A breakpoint set with ADD_BREAKPOINT traps during a CONTINUE, and NTF_PAUSE reports reason 2
// (breakpoint) with the address. The program loops forever (JP to itself), so only the breakpoint
// stops it.
func TestContinueStopsOnBreakpoint(t *testing.T) {
	// 0x8000: NOP; NOP; JP 0x8000  -- an infinite loop through 0x8002
	m := newExecMachine([]byte{0x00, 0x00, 0xC3, 0x00, 0x80}, 0x8000)
	c, _ := serve(t, m, nil, true)

	// Breakpoint at 0x8002 (the JP). ADD_BREAKPOINT: addr(2) bank(1) cond(0-term).
	resp, err := c.Do(dzrp.CmdAddBreakpoint, []byte{0x02, 0x80, 0x00, 0x00})
	if err != nil {
		t.Fatal(err)
	}
	if id := le2(resp.Payload, 0); id == 0 {
		t.Fatal("ADD_BREAKPOINT returned id 0")
	}

	if _, err := c.Do(dzrp.CmdContinue, continuePayload(0, 0)); err != nil {
		t.Fatal(err)
	}
	reason, addr, bank := readPause(t, c)
	if reason != dzrp.BreakBreakpoint {
		t.Errorf("stop reason %d, want %d (breakpoint)", reason, dzrp.BreakBreakpoint)
	}
	if addr != 0x8002 {
		t.Errorf("break address 0x%04X, want 0x8002", addr)
	}
	// 0x8002 is in the 48K's RAM slot, DeZog bank index 1, so the byte is 2: the value DeZog set
	// the breakpoint with (ADD_BREAKPOINT `02 80 02 00` from a real session). With 0 here DeZog's
	// long-address lookup misses and it resumes silently.
	if bank != 2 {
		t.Errorf("NTF_PAUSE bank byte %d, want 2 (48K RAM, DeZog bank 1 + 1)", bank)
	}
}

// A stop at one of CONTINUE's temporary breakpoints -- DeZog's step over, step into and step out
// are a CONTINUE to the next instruction, or the return -- is reported with reason 0 and the
// address, as the reference servers do: reason 2 there made DeZog, which has no breakpoint at
// that address, continue past its own step. A permanent breakpoint at the same address is still
// reason 2.
func TestTemporaryBreakpointStopsWithReasonNone(t *testing.T) {
	// 0x8000: NOP; NOP; NOP; JP 0x8000
	m := newExecMachine([]byte{0x00, 0x00, 0x00, 0xC3, 0x00, 0x80}, 0x8000)
	c, _ := serve(t, m, nil, true)
	if _, err := c.Do(dzrp.CmdContinue, continuePayload(0x8001, 0)); err != nil {
		t.Fatal(err)
	}
	reason, addr, bank := readPause(t, c)
	if reason != dzrp.BreakNone || addr != 0x8001 || bank != 2 {
		t.Errorf("temporary stop: reason %d at 0x%04X bank %d, want 0 at 0x8001 bank 2", reason, addr, bank)
	}
	// A permanent breakpoint at 0x8002, and a temporary one there too: the permanent one wins.
	if _, err := c.Do(dzrp.CmdAddBreakpoint, []byte{0x02, 0x80, 0x02, 0x00}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Do(dzrp.CmdContinue, continuePayload(0x8002, 0)); err != nil {
		t.Fatal(err)
	}
	reason, addr, _ = readPause(t, c)
	if reason != dzrp.BreakBreakpoint || addr != 0x8002 {
		t.Errorf("stop with both: reason %d at 0x%04X, want 2 at 0x8002", reason, addr)
	}
}

// The bank byte follows the slot of the address: ROM addresses on a 48K report 1 (bank 0 + 1).
func TestPauseBankByteForROMAddress(t *testing.T) {
	// 0x0010: NOP; JP 0x0010 -- the tiny CPU has no ROM write protection, so code runs there.
	m := newExecMachine([]byte{0x00, 0xC3, 0x10, 0x00}, 0x0010)
	c, _ := serve(t, m, nil, true)
	if _, err := c.Do(dzrp.CmdAddBreakpoint, []byte{0x11, 0x00, 0x01, 0x00}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Do(dzrp.CmdContinue, continuePayload(0, 0)); err != nil {
		t.Fatal(err)
	}
	_, addr, bank := readPause(t, c)
	if addr != 0x0011 || bank != 1 {
		t.Errorf("stop at 0x%04X bank %d, want 0x0011 bank 1", addr, bank)
	}
}

// A conditional breakpoint is accepted and stops at its address: DeZog evaluates the condition
// itself on each hit and resumes when it is false, so the remote's part is only the stop. (v1
// refused it with id 0, which DeZog reported as a failed breakpoint.)
func TestAddBreakpointWithConditionAccepted(t *testing.T) {
	// 0x8000: NOP; NOP; JP 0x8000
	m := newExecMachine([]byte{0x00, 0x00, 0xC3, 0x00, 0x80}, 0x8000)
	c, _ := serve(t, m, nil, true)
	// condition "A==1" after the 3 address bytes (0x8002, bank 2), 0-terminated.
	payload := append([]byte{0x02, 0x80, 0x02}, append([]byte("A==1"), 0)...)
	resp, err := c.Do(dzrp.CmdAddBreakpoint, payload)
	if err != nil {
		t.Fatal(err)
	}
	if id := le2(resp.Payload, 0); id == 0 {
		t.Fatal("conditional breakpoint got id 0, want a real id")
	}
	if _, err := c.Do(dzrp.CmdContinue, continuePayload(0, 0)); err != nil {
		t.Fatal(err)
	}
	reason, addr, _ := readPause(t, c)
	if reason != dzrp.BreakBreakpoint || addr != 0x8002 {
		t.Errorf("stop reason %d at 0x%04X, want breakpoint at 0x8002", reason, addr)
	}
}

// CMD_INIT clears the breakpoints and client watchpoints of the session: DeZog re-sends its own
// after INIT, so a restarted debug session against a machine that kept running must not inherit
// the previous session's stops.
func TestInitClearsBreakpointsAndWatches(t *testing.T) {
	// 0x8000: NOP; NOP; JP 0x8000
	m := newExecMachine([]byte{0x00, 0x00, 0xC3, 0x00, 0x80}, 0x8000)
	c, _ := serve(t, m, nil, true)
	if _, err := c.Do(dzrp.CmdAddBreakpoint, []byte{0x02, 0x80, 0x02, 0x00}); err != nil {
		t.Fatal(err)
	}
	// A one-byte write watch at 0x9000: addr(2) bank(1) size(2) access(1 = write).
	if _, err := c.Do(dzrp.CmdAddWatchpoint, []byte{0x00, 0x90, 0x02, 0x01, 0x00, 0x02}); err != nil {
		t.Fatal(err)
	}
	if m.eng.ViewCount() != 1 {
		t.Fatalf("views before INIT: %d, want 1 (the client watch)", m.eng.ViewCount())
	}
	// INIT: client version 2.0.0 and a name.
	if _, err := c.Do(dzrp.CmdInit, append([]byte{2, 0, 0}, append([]byte("test"), 0)...)); err != nil {
		t.Fatal(err)
	}
	if m.eng.ViewCount() != 0 {
		t.Errorf("views after INIT: %d, want 0", m.eng.ViewCount())
	}
	// The old breakpoint is gone: a continue runs through 0x8002 without stopping, and only a
	// CMD_PAUSE stops it, with the manual reason.
	if _, err := c.Do(dzrp.CmdContinue, continuePayload(0, 0)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if _, err := c.Do(dzrp.CmdPause, nil); err != nil {
		t.Fatal(err)
	}
	reason, _, _ := readPause(t, c)
	if reason != dzrp.BreakManual {
		t.Errorf("after INIT the run stopped with reason %d, want %d (manual: the old breakpoint must be gone)", reason, dzrp.BreakManual)
	}
}

// CMD_PAUSE stops a running machine and NTF_PAUSE reports reason 1 (manual).
func TestPauseStopsRun(t *testing.T) {
	m := newExecMachine([]byte{0xC3, 0x00, 0x80}, 0x8000) // JP 0x8000 forever
	c, _ := serve(t, m, nil, true)
	if _, err := c.Do(dzrp.CmdContinue, continuePayload(0, 0)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Do(dzrp.CmdPause, nil); err != nil {
		t.Fatal(err)
	}
	reason, addr, bank := readPause(t, c)
	if reason != dzrp.BreakManual {
		t.Errorf("stop reason %d, want %d (manual)", reason, dzrp.BreakManual)
	}
	if addr != 0 || bank != 0 {
		t.Errorf("manual pause reports 0x%04X bank %d, want address 0 bank 0 as the reference servers send", addr, bank)
	}
}

// A client watchpoint traps when the watched byte is written, and NTF_PAUSE reports reason 4
// (watch write). The program writes A to 0x9000 then loops.
func TestContinueStopsOnWatchpoint(t *testing.T) {
	// 0x8000: LD A,0x55; LD (0x9000),A; JP 0x8005 (loop after the write)
	prog := []byte{0x3E, 0x55, 0x32, 0x00, 0x90, 0xC3, 0x05, 0x80}
	m := newExecMachine(prog, 0x8000)
	c, _ := serve(t, m, nil, true)

	// Watch 1 byte at 0x9000, write access (bit 1).
	resp, err := c.Do(dzrp.CmdAddWatchpoint, []byte{0x00, 0x90, 0x00, 0x01, 0x00, 0x02})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Payload[0] != dzrp.ErrOK {
		t.Fatalf("ADD_WATCHPOINT error byte %d", resp.Payload[0])
	}

	if _, err := c.Do(dzrp.CmdContinue, continuePayload(0, 0)); err != nil {
		t.Fatal(err)
	}
	reason, addr, _ := readPause(t, c)
	if reason != dzrp.BreakWatchWrite {
		t.Errorf("stop reason %d, want %d (watch write)", reason, dzrp.BreakWatchWrite)
	}
	// NTF_PAUSE must report the WATCHED address (0x9000), not the PC that wrote it, so DeZog can map
	// it back to the label it watched.
	if addr != 0x9000 {
		t.Errorf("watchpoint stop address 0x%04X, want 0x9000 (the watched address, not the writer PC)", addr)
	}
}

// A read-access watchpoint is refused (the engine watches writes only).
func TestAddWatchpointReadRefused(t *testing.T) {
	m := newExecMachine([]byte{0xC3, 0x00, 0x80}, 0x8000)
	c, _ := serve(t, m, nil, true)
	resp, err := c.Do(dzrp.CmdAddWatchpoint, []byte{0x00, 0x90, 0x00, 0x01, 0x00, 0x01}) // read
	if err != nil {
		t.Fatal(err)
	}
	if resp.Payload[0] == dzrp.ErrOK {
		t.Error("read-access watchpoint accepted, want refused")
	}
}

// continuePayload builds a CMD_CONTINUE body with two optional temp breakpoints (0 addr => the
// enable byte is 0). altCmd 0 and the four unused bytes follow.
func continuePayload(bp1, bp2 uint16) []byte {
	en := func(a uint16) byte {
		if a != 0 {
			return 1
		}
		return 0
	}
	return []byte{
		en(bp1), byte(bp1), byte(bp1 >> 8),
		en(bp2), byte(bp2), byte(bp2 >> 8),
		0,          // altCmd CONTINUE
		0, 0, 0, 0, // unused
	}
}

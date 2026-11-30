// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"bufio"
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/ha1tch/zenzx/pkg/debug"
	"github.com/ha1tch/zenzx/pkg/debugcmd"
)

func runDebug(t *testing.T, zx *ZenZX, line string) string {
	t.Helper()
	cmd, err := debugcmd.ParseFor(zx.Engine(), line)
	if err != nil {
		t.Fatalf("%s: %v", line, err)
	}
	out, _, err := debugcmd.Exec(zx.Engine(), cmd)
	if err != nil {
		t.Fatalf("%s: %v", line, err)
	}
	return out
}

// The debugger reaches a 128K's banks and a Next's pages whether or not the CPU can see them:
// PAGE:ADDR in mem, dis, set, view and watch, through the machine's own page reads and writes.
func TestDebuggerReadsAndWritesPagesTheCPUCannotSee(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	zx.memory.Enable128K()
	zx.is128K = true
	// bank 3 is not paged in: the CPU sees bank 0 at 0xC000
	zx.memory.SetPaging(0)
	if err := zx.memory.PokePage(3, 0x0100, []byte{0x3E, 0x2A, 0xC9}); err != nil { // LD A,42; RET
		t.Fatal(err)
	}

	out := runDebug(t, zx, "mem 3:0100 3")
	if !strings.HasPrefix(out, " 3:0100  3E 2A C9") {
		t.Errorf("mem in a page:\n%s", out)
	}
	if out := runDebug(t, zx, "mem C100 3"); strings.HasPrefix(out, " C100  3E 2A C9") {
		t.Errorf("the CPU's view shows bank 3's bytes while bank 0 is paged in:\n%s", out)
	}
	if out := runDebug(t, zx, "dis 3:0100 2"); !strings.Contains(out, "3:0100") || !strings.Contains(out, "LD A,0x2A") {
		t.Errorf("dis in a page:\n%s", out)
	}
	if out := runDebug(t, zx, "set (3:0101) 7"); out != " (3:0101)=07" {
		t.Errorf("set in a page: %q", out)
	}
	if b, _ := zx.memory.PeekPage(3, 0x0101, 1); b[0] != 7 {
		t.Errorf("the page byte is %02X after set, want 07", b[0])
	}
	if out := runDebug(t, zx, "view 3:0101 u8 as seven"); !strings.Contains(out, "3:0101") || !strings.Contains(out, "= 7") {
		t.Errorf("view in a page:\n%s", out)
	}
	// the view follows the page, not the CPU's view of C101
	zx.memory.SetPaging(3) // now bank 3 is at 0xC000
	if out := runDebug(t, zx, "mem C100 3"); !strings.HasPrefix(out, " C100  3E 07 C9") {
		t.Errorf("after paging bank 3 in, the CPU's view:\n%s", out)
	}
	zx.memory.SetPaging(0)
	if out := runDebug(t, zx, "view"); !strings.Contains(out, "seven") || !strings.Contains(out, "= 7") {
		t.Errorf("the page view with the bank paged out again:\n%s", out)
	}

	// a page the machine does not have, and a breakpoint in a page, are refused
	for _, bad := range []string{"mem 8:0000", "mem 3:4000", "break 3:0100"} {
		cmd, err := debugcmd.Parse(bad)
		if err == nil {
			_, _, err = debugcmd.Exec(zx.Engine(), cmd)
		}
		if err == nil {
			t.Errorf("%s was accepted", bad)
		}
	}

	// a 48K has no pages at all
	zx48 := NewZenZX(AudioBackendOto)
	if cmd, err := debugcmd.Parse("mem 0:0000"); err == nil {
		if _, _, err := debugcmd.Exec(zx48.Engine(), cmd); err == nil || !strings.Contains(err.Error(), "no paged memory") {
			t.Errorf("a 48K accepted a page: %v", err)
		}
	}
}

// A watch on a byte in a page fires when that byte changes, even through a write to the page
// while it is paged in at another address, and names the page in the stop.
func TestDebuggerWatchesAByteInAPage(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	zx.memory.Enable128K()
	zx.is128K = true
	zx.memory.SetPaging(0)
	runDebug(t, zx, "watch 3:0200")
	if out := runDebug(t, zx, "watch"); !strings.Contains(out, "@3:0200") {
		t.Errorf("the watch list:\n%s", out)
	}
	// 0x8000: LD A,0x55; LD (0xC200),A; JP 0x8005 -- with bank 3 paged in, 0xC200 is 3:0200
	for i, b := range []byte{0x3E, 0x55, 0x32, 0x00, 0xC2, 0xC3, 0x05, 0x80} {
		zx.memory.Write(0x8000+uint16(i), b)
	}
	zx.memory.SetPaging(3)
	zx.cpu.PC = 0x8000
	r := zx.Engine().StepN(2)
	w, ok := r.(debug.StopWatch)
	if !ok || !w.Paged || w.Page != 3 || w.Addr != 0x0200 || w.New != 0x55 {
		t.Fatalf("after the write the stop is %v, want a watch on 3:0200 -> 55", r)
	}
	if s := debug.StopString(r); !strings.Contains(s, "watch @3:0200") {
		t.Errorf("the stop reads %q", s)
	}
}

// Scripts reach pages the same way: wait-mem, expect-mem and dump-mem take PAGE:ADDR.
func TestScriptMemoryVerbsReachPages(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	zx.memory.Enable128K()
	zx.is128K = true
	zx.memory.SetPaging(0)
	if err := zx.memory.PokePage(6, 0x0010, []byte{0x34, 0x12}); err != nil {
		t.Fatal(err)
	}
	script, err := parseScript(bufio.NewScanner(strings.NewReader("0 expect-mem 6:0010 u16 == 4660\n0 dump-mem 6:0010 16 word\n0 dump-mem 6:0010 8 byte\n")), "t.zen")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	SetLogOutput(&out)
	t.Cleanup(func() { SetLogOutput(nil) })
	s := NewScheduler(script, ScheduleConfig{})
	s.Tick(zx)
	if s.ExpectFailures() != 0 || !strings.Contains(out.String(), "word=4660") || !strings.Contains(out.String(), "byte=52") {
		t.Errorf("failures %d, output:\n%s", s.ExpectFailures(), out.String())
	}
}

// CMD_GET_REGISTERS reports the paging as it is, so DeZog's Memory Banks pane and its long
// addresses follow a program's paging: a 128K's four slots, a +3's special modes, a Next's
// eight; a 48K leaves the default layout to the session.
func TestDZRPSlotsFollowThePaging(t *testing.T) {
	m := NewZenZX(AudioBackendOto)
	if s := m.DZRPMachine().(interface{ Slots() []uint16 }).Slots(); s != nil {
		t.Errorf("a 48K reports slots %v, want none (the default layout)", s)
	}
	m.memory.Enable128K()
	m.is128K = true
	m.memory.SetPaging(0)
	slots := m.DZRPMachine().(interface{ Slots() []uint16 })
	if got, want := slots.Slots(), []uint16{8, 5, 2, 0}; !reflect.DeepEqual(got, want) {
		t.Errorf("128K at reset: %v, want %v", got, want)
	}
	m.memory.SetPaging(0x13) // bank 3 at C000, ROM 1
	if got, want := slots.Slots(), []uint16{9, 5, 2, 3}; !reflect.DeepEqual(got, want) {
		t.Errorf("128K after 7FFD=13: %v, want %v", got, want)
	}

	p3 := NewZenZX(AudioBackendOto)
	p3.memory.EnablePlus3()
	p3.is128K = true
	p3.memory.SetPaging(0)
	p3.memory.SetPlus3Paging(0x05) // special mode 2: banks 4,5,6,3
	if got, want := p3.DZRPMachine().(interface{ Slots() []uint16 }).Slots(), []uint16{4, 5, 6, 3}; !reflect.DeepEqual(got, want) {
		t.Errorf("+3 special mode 2: %v, want %v", got, want)
	}

	nx := NewZenZX(AudioBackendOto)
	nx.memory.EnableNext()
	for s, pg := range []uint8{255, 255, 10, 11, 4, 5, 0, 1} { // the Next's boot layout
		nx.memory.SetNextSlot(s, pg)
	}
	nx.memory.SetNextSlot(7, 40)
	got := nx.DZRPMachine().(interface{ Slots() []uint16 }).Slots()
	if len(got) != 8 || got[0] != 254 || got[1] != 255 || got[7] != 40 {
		t.Errorf("Next slots: %v, want ROM 254 255 ... and page 40 in slot 7", got)
	}
}

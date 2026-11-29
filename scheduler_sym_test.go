// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ha1tch/zendis/pkg/disasm"
	"github.com/ha1tch/zenzx/pkg/debug"
)

// writeSym writes a zenas-format .sym file and returns its path.
func writeSym(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "game.sym")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// A script's sym reads into the machine's one shared table, so a debugger engine over the same
// machine resolves the names a script loaded -- the HUD's Watches window would show them. sym -
// forgets them.
func TestScriptSymSharesTheMachineTable(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	s := NewScheduler(&Script{}, ScheduleConfig{})
	path := writeSym(t, "frames\t\tEQU 0C000H\nscore\t\tEQU 0D000H\n")

	if err := s.doSym(zx, Action{Args: []string{path}}); err != nil {
		t.Fatal(err)
	}
	// A debugger engine over the same machine sees the names the script loaded.
	e := debug.NewEngine(hudlessAdapter{zx}, zx.Symbols(), disasm.TargetZ80)
	if addr, ok := e.Resolve("frames"); !ok || addr != 0xC000 {
		t.Errorf("the debugger engine did not see the script's symbol frames: %04X, %v", addr, ok)
	}
	if zx.Symbols().Len() != 2 {
		t.Errorf("the machine table has %d names, want 2", zx.Symbols().Len())
	}

	// sym - forgets them, on the same shared table.
	if err := s.doSym(zx, Action{Args: []string{"-"}}); err != nil {
		t.Fatal(err)
	}
	if zx.Symbols().Len() != 0 {
		t.Error("sym - did not forget the machine's symbols")
	}
	if _, ok := e.Resolve("frames"); ok {
		t.Error("frames still resolves in the engine after sym -")
	}
}

// expect-mem reads a typed, named condition through the shared core: a 16-bit value by its
// symbol, decimal by default, and refuses a value that does not fit the width.
func TestScriptExpectMemTypedAndNamed(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	s := NewScheduler(&Script{}, ScheduleConfig{})
	path := writeSym(t, "lives\t\tEQU 0C000H\n")
	if err := s.doSym(zx, Action{Args: []string{path}}); err != nil {
		t.Fatal(err)
	}
	// lives = 1000 as 16 bits, low byte first, at 0xC000.
	zx.Debug().WriteMem(0xC000, []byte{0xE8, 0x03})

	// expect-mem lives u16 == 1000 passes; the count stays 0.
	if err := s.doExpectMem(zx, Action{Args: []string{"lives", "u16", "==", "1000"}}); err != nil {
		t.Fatal(err)
	}
	if s.expectFailures != 0 {
		t.Errorf("a true typed expect-mem counted a failure")
	}
	// lives == 1000 with no type is a byte view, and 1000 does not fit a byte: a parse error now
	// (the typed model is stricter than the old byte-only read, which silently never matched).
	if err := s.doExpectMem(zx, Action{Args: []string{"lives", "==", "1000"}}); err == nil {
		t.Error("expect-mem accepted 1000 for an untyped (byte) view")
	}
	// the byte it does read: lives (low byte) is 0xE8 = 232.
	if err := s.doExpectMem(zx, Action{Args: []string{"lives", "==", "#232"}}); err != nil {
		t.Fatal(err)
	}
	if s.expectFailures != 0 {
		t.Errorf("lives low byte == 232 should pass; failures %d", s.expectFailures)
	}
	// changes is for wait-mem, refused by expect-mem.
	if err := s.doExpectMem(zx, Action{Args: []string{"lives", "changes"}}); err == nil {
		t.Error("expect-mem accepted changes")
	}
}

// --- a minimal MachineView for a standalone engine in these tests ---

type hudlessAdapter struct{ zx *ZenZX }

func (a hudlessAdapter) Regs() debug.Regs { return debug.Regs{} }
func (a hudlessAdapter) PC() uint16       { return 0 }
func (a hudlessAdapter) SetPC(uint16)     {}
func (a hudlessAdapter) SetReg(string, uint16) bool {
	return false
}
func (a hudlessAdapter) ReadMem(addr uint16, n int) []byte { return a.zx.Debug().ReadMem(addr, n) }
func (a hudlessAdapter) WriteMem(addr uint16, d []byte)    { a.zx.Debug().WriteMem(addr, d) }
func (a hudlessAdapter) Step() int                         { return 4 }
func (a hudlessAdapter) Halted() bool                      { return true }

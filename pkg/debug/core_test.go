// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debug

import (
	"strings"
	"testing"
)

// ParseAddr reads each base by its prefix, bare as hex, and refuses what is not a number or does
// not fit 16 bits -- it never truncates.
func TestParseAddr(t *testing.T) {
	for _, c := range []struct {
		s    string
		want uint16
		ok   bool
	}{
		{"8000", 0x8000, true}, // bare is hex
		{"$8000", 0x8000, true},
		{"0x8000", 0x8000, true},
		{"0X8000", 0x8000, true},
		{"#1000", 1000, true},
		{"%1010", 10, true},
		{"FFFF", 0xFFFF, true},
		{"0", 0, true},
		{"10000", 0, false},  // 0x10000 is over 64K, refused not truncated
		{"#65536", 0, false}, // decimal over 64K
		{"$1FFFF", 0, false},
		{"ten", 0, false},
		{"", 0, false},
		{"%102", 0, false}, // 2 is no binary digit
	} {
		got, err := ParseAddr(c.s)
		if (err == nil) != c.ok || (c.ok && got != c.want) {
			t.Errorf("ParseAddr(%q) = %#04x, %v; want %#04x, ok %v", c.s, got, err, c.want, c.ok)
		}
	}
}

// Operand resolves a known name to its address and falls back to ParseAddr for anything else, so
// a symbol called face is that symbol and $face is the address.
func TestOperand(t *testing.T) {
	e, _ := newEngineWith(nil, 0)
	// face=0x1234 as a label; a bare "face" must resolve to it, "$face"/"0xface" to the address.
	if _, err := e.AddSymbols(strings.NewReader("face\t\tEQU 01234H\nother\t\tEQU 05678H\n")); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		tok  string
		want uint16
		ok   bool
	}{
		{"face", 0x1234, true},  // the symbol
		{"$face", 0xFACE, true}, // the address, not the symbol
		{"0xface", 0xFACE, true},
		{"8000", 0x8000, true}, // a plain address
		{"nothere", 0, false},  // an unknown name that is not a number
	} {
		got, err := e.Operand(c.tok)
		if (err == nil) != c.ok || (c.ok && got != c.want) {
			t.Errorf("Operand(%q) = %#04x, %v; want %#04x, ok %v", c.tok, got, err, c.want, c.ok)
		}
	}
}

// A Condition tests two ways: Holds is the level (true now?), Fired is the edge (come true since
// last?). Seed gives Fired a baseline so a condition armed while it already holds does not fire
// until it has been false and holds again.
func TestConditionLevelAndEdge(t *testing.T) {
	_, m := newEngineWith(nil, 0)
	v := View{Name: "n", Addr: 0x9000, Kind: ViewByte}
	c := Condition{Cond: StopCond{Op: StopGe, Value: 3}}

	m.mem[0x9000] = 5 // already holds
	if !c.Holds(v, m.ReadMem) {
		t.Error("Holds is false at 5 >= 3")
	}
	c.Seed(v, m.ReadMem) // baseline: it holds now
	if c.Fired(v, m.ReadMem) {
		t.Error("Fired at once for a condition armed while it already held")
	}
	m.mem[0x9000] = 1 // falls below
	if c.Holds(v, m.ReadMem) || c.Fired(v, m.ReadMem) {
		t.Error("held/fired at 1 < 3")
	}
	m.mem[0x9000] = 4 // comes true again
	if !c.Fired(v, m.ReadMem) {
		t.Error("did not fire when it came true anew")
	}
	if c.Fired(v, m.ReadMem) {
		t.Error("fired twice for a value that stayed true")
	}

	// changes: Holds is always false, Fired on any different reading.
	ch := Condition{Cond: StopCond{Op: StopChanges}}
	ch.Seed(v, m.ReadMem)
	if ch.Holds(v, m.ReadMem) {
		t.Error("Holds is true for a changes condition")
	}
	if ch.Fired(v, m.ReadMem) {
		t.Error("changes fired with no change")
	}
	m.mem[0x9000] = 7
	if !ch.Fired(v, m.ReadMem) {
		t.Error("changes did not fire on a new value")
	}
}

// AddFile bumps the version; Forget bumps it and empties.
func TestSymbolsVersion(t *testing.T) {
	s := NewSymbols()
	v0 := s.Version()
	if _, err := s.AddFile(strings.NewReader("start\t\tEQU 08000H\nnext\t\tEQU 08006H\n")); err != nil {
		t.Fatal(err)
	}
	if s.Version() == v0 {
		t.Error("the version did not change on AddFile")
	}
	if addr, ok := s.Resolve("start"); !ok || addr != 0x8000 {
		t.Errorf("start resolved to %#04x, %v", addr, ok)
	}
	v1 := s.Version()
	s.Forget()
	if s.Version() == v1 || s.Len() != 0 {
		t.Error("Forget did not bump the version and empty the table")
	}
	if _, ok := s.Resolve("start"); ok {
		t.Error("start still resolves after Forget")
	}
}

// A view made from a symbol follows the symbol to its new address when a later sym changes the
// table, and reports it; a view made from a bare address does not move. A view whose symbol the
// new table lacks keeps its address and counts as orphaned.
func TestSyncSymbolsFollowsNamedViews(t *testing.T) {
	e, _ := newEngineWith(nil, 0)
	e.AddSymbols(strings.NewReader("frames\t\tEQU 0C000H\nscore\t\tEQU 0D000H\n"))
	// one view made from a symbol, one from a bare address.
	e.SetView("", View{Name: "frames", Addr: 0xC000, Symbol: "frames", Kind: ViewWord})
	e.SetView("", View{Name: "spot", Addr: 0x9000, Kind: ViewByte}) // no Symbol: a bare address
	e.SyncSymbols()                                                 // engine now level with the table

	// a rebuilt program loaded afresh (sym - then sym FILE, as the reload workflow is): frames
	// moved, score is gone.
	e.SetSymbols(nil)
	e.AddSymbols(strings.NewReader("frames\t\tEQU 0C100H\n"))
	moved, orphaned := e.SyncSymbols()
	if moved != 1 || orphaned != 0 {
		t.Errorf("sync reported moved=%d orphaned=%d, want 1, 0", moved, orphaned)
	}
	if _, v := e.FindView("frames"); v.Addr != 0xC100 {
		t.Errorf("frames did not follow its symbol: at %04X, want C100", v.Addr)
	}
	if _, v := e.FindView("spot"); v.Addr != 0x9000 {
		t.Errorf("the bare-address view moved to %04X", v.Addr)
	}
	// forget the table entirely: frames loses its symbol, keeps its address, counts orphaned.
	e.SetSymbols(nil)
	moved, orphaned = e.SyncSymbols()
	if moved != 0 || orphaned != 1 {
		t.Errorf("after forget: moved=%d orphaned=%d, want 0, 1", moved, orphaned)
	}
	if _, v := e.FindView("frames"); v.Addr != 0xC100 {
		t.Errorf("an orphaned view lost its saved address: %04X", v.Addr)
	}
}

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debug

import (
	"strings"
	"testing"

	"github.com/ha1tch/zendis/pkg/disasm"
)

// A symbol file as zenas and pasmo write it.
const testSym = "start\t\tEQU 08000H\n" +
	"loop\t\tEQU 08006H\n" +
	"score\t\tEQU 09000H\n" +
	"lives\t\tEQU 09004H\n"

// With a symbol file read, an instruction whose address has a name carries it as its label, a
// jump or a call names its target, an instruction that reads or writes memory names the address,
// and a number that is only a value is left a number. Without one, nothing changes.
func TestSymbolsNameADisassembly(t *testing.T) {
	prog := []byte{
		0x21, 0x00, 0x90, // 8000 LD HL,0x9000      a value: not named
		0x3A, 0x04, 0x90, // 8003 LD A,(0x9004)     memory: lives
		0x32, 0x00, 0x90, // 8006 LD (0x9000),A     memory: score; this address is loop
		0xC3, 0x06, 0x80, // 8009 JP 0x8006         loop
		0xCD, 0x00, 0x80, // 800C CALL 0x8000       start
		0x18, 0xF6, //       800F JR 0x8007         nothing is called that
		0xDB, 0xFE, //       8011 IN A,(0xFE)       a port, not an address
	}
	e, _ := newEngineWith(prog, 0x8000)

	plain := e.Disasm(0x8000, 7)
	for _, in := range plain {
		if in.Label != "" {
			t.Errorf("with no symbols %04X has the label %q", in.Addr, in.Label)
		}
	}
	if e.SymbolCount() != 0 || e.Symbols().Len() != 0 {
		t.Error("an engine starts with symbols")
	}
	if _, ok := e.Resolve("start"); ok {
		t.Error("a name resolves with no symbols")
	}

	n, err := e.AddSymbols(strings.NewReader(testSym))
	if err != nil || n != 4 || e.SymbolCount() != 4 {
		t.Fatalf("read %d symbols (%d in the engine): %v", n, e.SymbolCount(), err)
	}
	named := e.Disasm(0x8000, 7)
	for i, want := range []struct{ label, operands string }{
		{"start", "HL,0x9000"},
		{"", "A,(lives)"},
		{"loop", "(score),A"},
		{"", "loop"},
		{"", "start"},
		{"", plain[5].Operands},
		{"", plain[6].Operands},
	} {
		if named[i].Label != want.label || named[i].Operands != want.operands {
			t.Errorf("%04X: label %q operands %q, want %q and %q (plain: %q)",
				named[i].Addr, named[i].Label, named[i].Operands, want.label, want.operands, plain[i].Operands)
		}
		if named[i].Mnemonic != plain[i].Mnemonic || named[i].Length != plain[i].Length {
			t.Errorf("%04X: the symbols changed the instruction itself", named[i].Addr)
		}
	}

	for name, want := range map[string]uint16{"start": 0x8000, "loop": 0x8006, "SCORE": 0x9000, "Lives": 0x9004} {
		if got, ok := e.Resolve(name); !ok || got != want {
			t.Errorf("%s resolves to %04X (%v), want %04X", name, got, ok, want)
		}
	}
	if _, ok := e.Resolve("nothing"); ok {
		t.Error("a name the file does not have resolves")
	}
	if name, ok := e.Label(0x9004); !ok || name != "lives" {
		t.Errorf("9004 is called %q", name)
	}

	// A second file adds to the first; forgetting them leaves the disassembly as it was.
	if _, err := e.AddSymbols(strings.NewReader("extra\t\tEQU 0800CH\n")); err != nil || e.SymbolCount() != 5 {
		t.Errorf("a second file left %d symbols: %v", e.SymbolCount(), err)
	}
	if got := e.Disasm(0x800C, 1)[0].Label; got != "extra" {
		t.Errorf("the second file's name is not used: %q", got)
	}
	e.SetSymbols(nil)
	for i, in := range e.Disasm(0x8000, 7) {
		if in.Label != "" || in.Operands != plain[i].Operands {
			t.Errorf("after forgetting, %04X is %q %q", in.Addr, in.Label, in.Operands)
		}
	}
	if _, err := e.AddSymbols(strings.NewReader("this is not a symbol file\n")); err == nil && e.SymbolCount() != 0 {
		t.Error("a file that is no symbol file gave symbols")
	}
}

// The engine decodes in the instruction set it is told to: a Z80N instruction is one on a Next
// and undefined on a Z80, and the target can be changed for a machine that becomes another model.
func TestSetTargetChoosesTheInstructionSet(t *testing.T) {
	e, _ := newEngineWith([]byte{0xED, 0x91, 0x07, 0x03}, 0x8000) // NEXTREG 0x07,0x03
	if e.Target() != disasm.TargetZ80 {
		t.Fatal("the test engine is not a Z80's")
	}
	if in := e.Disasm(0x8000, 1)[0]; !in.Undefined {
		t.Errorf("on a Z80, ED 91 decodes as %s %s", in.Mnemonic, in.Operands)
	}
	e.SetTarget(disasm.TargetZ80N)
	if in := e.Disasm(0x8000, 1)[0]; in.Undefined || in.Mnemonic != "NEXTREG" || in.Length != 4 {
		t.Errorf("on a Z80N, ED 91 07 03 decodes as %s %s (%d bytes, undefined %v)", in.Mnemonic, in.Operands, in.Length, in.Undefined)
	}
	e.SetTarget(disasm.TargetZ80)
	if in := e.Disasm(0x8000, 1)[0]; !in.Undefined {
		t.Error("back on a Z80, it is defined")
	}
}

// Every kind of view writes the bytes at its address as its type says.
func TestViewsFormatNumbersAndText(t *testing.T) {
	e, m := newEngineWith(nil, 0)
	m.load(0x9000, []byte{0x34, 0x12, 0x78, 0x56}) // 0x56781234
	m.load(0x9010, []byte{0x99, 0x45, 0x0A})       // BCD, and one byte that is not
	m.load(0x9020, []byte("HELLO\x00WORLD"))
	m.load(0x9030, append([]byte{5}, []byte("Pascal!")...))
	m.load(0x9040, []byte{'A', 'B', 0x01, 0x80, 'E', 'F', 'G', 'H', 'I'})

	for _, c := range []struct {
		v    View
		want string
	}{
		{View{Addr: 0x9000, Kind: ViewByte, Base: BaseDec}, "52"},
		{View{Addr: 0x9000, Kind: ViewByte, Base: BaseHex}, "$34"},
		{View{Addr: 0x9000, Kind: ViewByte, Base: BaseBin}, "%00110100"},
		{View{Addr: 0x9000, Kind: ViewByte, Base: BaseBCD}, "34"},
		{View{Addr: 0x9000, Kind: ViewWord, Base: BaseDec}, "4660"},
		{View{Addr: 0x9000, Kind: ViewWord, Base: BaseHex}, "$1234"},
		{View{Addr: 0x9000, Kind: ViewWord, Base: BaseBin}, "%00010010 00110100"},
		{View{Addr: 0x9000, Kind: ViewWord, Base: BaseBCD}, "1234"},
		{View{Addr: 0x9000, Kind: ViewLong, Base: BaseDec}, "1450709556"},
		{View{Addr: 0x9000, Kind: ViewLong, Base: BaseHex}, "$56781234"},
		{View{Addr: 0x9000, Kind: ViewLong, Base: BaseBin}, "%01010110 01111000 00010010 00110100"},
		{View{Addr: 0x9000, Kind: ViewLong, Base: BaseBCD}, "56781234"},
		{View{Addr: 0x9010, Kind: ViewWord, Base: BaseBCD}, "4599"},
		{View{Addr: 0x9011, Kind: ViewWord, Base: BaseBCD}, "0?45"}, // 0A is no decimal digit
		{View{Addr: 0x9020, Kind: ViewStringZ}, `"HELLO"`},
		{View{Addr: 0x9025, Kind: ViewStringZ}, `""`},
		{View{Addr: 0x9030, Kind: ViewStringP}, `"Pasca"`},
		{View{Addr: 0x9025, Kind: ViewStringP}, `""`},
		{View{Addr: 0x9040, Kind: ViewChars, Len: 5}, `"AB..E"`},
		{View{Addr: 0x9040, Kind: ViewChars}, `"AB..EFGH"`}, // the default length
		{View{Addr: 0x9020, Kind: ViewChars, Len: 3}, `"HEL"`},
	} {
		if got := e.FormatView(c.v); got != c.want {
			t.Errorf("%04X as %s: %s, want %s", c.v.Addr, c.v.TypeString(), got, c.want)
		}
	}

	// Text with no end, and a Pascal length beyond the most that is read, are cut and say so.
	for i := 0; i < 200; i++ {
		m.mem[0xA000+i] = 'x'
	}
	if got := e.FormatView(View{Addr: 0xA000, Kind: ViewStringZ}); got != `"`+strings.Repeat("x", MaxViewText)+`"...` {
		t.Errorf("text with no end: %s", got)
	}
	m.mem[0xA000] = 200
	if got := e.FormatView(View{Addr: 0xA000, Kind: ViewStringP}); !strings.HasSuffix(got, `"...`) || len(got) != MaxViewText+5 {
		t.Errorf("a Pascal string of 200: %s", got)
	}
	// A number at the top of memory wraps round.
	m.mem[0xFFFF], m.mem[0x0000] = 0xCD, 0xAB
	if got := e.FormatView(View{Addr: 0xFFFF, Kind: ViewWord, Base: BaseHex}); got != "$ABCD" {
		t.Errorf("a word at FFFF: %s", got)
	}
}

// The words of a type are read into a view, each leaving the rest of it alone, and what is not
// a type is handed back.
func TestParseViewType(t *testing.T) {
	for _, c := range []struct {
		words string
		want  string
		rest  string
	}{
		{"u8", "u8 dec", ""}, {"byte hex", "u8 hex", ""}, {"word", "u16 dec", ""}, {"u16 bin", "u16 bin", ""},
		{"long bcd", "u32 bcd", ""}, {"hex u32", "u32 hex", ""}, {"HEX", "u8 hex", ""},
		{"asciiz", "asciiz", ""}, {"cstr", "asciiz", ""}, {"pascal", "pascal", ""}, {"pstr", "pascal", ""},
		{"char", "char 8", ""}, {"char 12", "char 12", ""}, {"chars 3", "char 3", ""},
		{"u16 hex in Game state", "u16 hex", "in Game state"}, {"as score", "u8 dec", "as score"},
		{"char 4 as tag", "char 4", "as tag"}, {"", "u8 dec", ""},
	} {
		var v View
		rest, err := ParseViewType(strings.Fields(c.words), &v)
		if err != nil || v.TypeString() != c.want || strings.Join(rest, " ") != c.rest {
			t.Errorf("%q: type %q, rest %q, error %v; want %q and %q", c.words, v.TypeString(), strings.Join(rest, " "), err, c.want, c.rest)
		}
	}
	for _, bad := range []string{"char 0", "char 65", "char -1"} {
		var v View
		if _, err := ParseViewType(strings.Fields(bad), &v); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	// A change of base keeps the width, and a change of width keeps the base.
	v := View{Kind: ViewLong, Base: BaseBCD}
	ParseViewType([]string{"hex"}, &v)
	if v.TypeString() != "u32 hex" {
		t.Errorf("hex over u32 bcd gave %s", v.TypeString())
	}
	ParseViewType([]string{"u8"}, &v)
	if v.TypeString() != "u8 hex" {
		t.Errorf("u8 over u32 hex gave %s", v.TypeString())
	}
}

// Views are kept in groups, in the order they were made; one of the same name is replaced, and
// moved when it is put in another group; a group goes with its last view.
func TestViewsAreKeptInGroups(t *testing.T) {
	e, _ := newEngineWith(nil, 0)
	if e.ViewCount() != 0 || len(e.ViewGroups()) != 0 {
		t.Fatal("an engine starts with views")
	}
	e.SetView("", View{Name: "score", Addr: 0x9000, Kind: ViewWord})
	e.SetView("", View{Name: "lives", Addr: 0x9004})
	e.SetView("Player", View{Name: "name", Addr: 0x9020, Kind: ViewStringZ})
	groups := func() string {
		var parts []string
		for _, g := range e.ViewGroups() {
			names := []string{}
			for _, v := range g.Views {
				names = append(names, v.Name)
			}
			parts = append(parts, g.Name+"["+strings.Join(names, ",")+"]")
		}
		return strings.Join(parts, " ")
	}
	if got := groups(); got != "Variables[score,lives] Player[name]" {
		t.Fatalf("the groups are %s", got)
	}
	// the same name again, with no group named: its type changes and it stays where it is
	e.SetView("", View{Name: "NAME", Addr: 0x9020, Kind: ViewChars, Len: 4})
	if g, v := e.FindView("name"); v == nil || g.Name != "Player" || v.Kind != ViewChars || e.ViewCount() != 3 {
		t.Errorf("after a change of type the groups are %s", groups())
	}
	// into another group: it moves
	e.SetView("player", View{Name: "lives", Addr: 0x9004})
	if got := groups(); got != "Variables[score] Player[NAME,lives]" {
		t.Errorf("after a move the groups are %s", got)
	}
	// a group's heading is the engine's to keep
	e.ViewGroups()[1].Collapsed = true
	if !e.ViewGroups()[1].Collapsed {
		t.Error("a group's heading does not stay collapsed")
	}
	// the last view of a group takes the group with it
	if !e.RemoveView("SCORE") || e.RemoveView("score") {
		t.Error("removing a view once did not remove it, or did twice")
	}
	if got := groups(); got != "Player[NAME,lives]" {
		t.Errorf("after the removal the groups are %s", got)
	}
	e.ClearViews()
	if e.ViewCount() != 0 {
		t.Error("clearing left views")
	}
}

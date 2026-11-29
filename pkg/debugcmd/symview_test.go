// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debugcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ha1tch/zendis/pkg/disasm"

	"github.com/ha1tch/zenzx/pkg/debug"
)

// flatMachine is 64K of memory and a program counter: enough for the commands that read and
// write memory. It executes nothing.
type flatMachine struct {
	mem [65536]byte
	pc  uint16
}

func (f *flatMachine) Regs() debug.Regs           { return debug.Regs{PC: f.pc} }
func (f *flatMachine) PC() uint16                 { return f.pc }
func (f *flatMachine) SetPC(a uint16)             { f.pc = a }
func (f *flatMachine) Halted() bool               { return true }
func (f *flatMachine) Step() int                  { return 4 }
func (f *flatMachine) SetReg(string, uint16) bool { return true }
func (f *flatMachine) ReadMem(a uint16, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = f.mem[a+uint16(i)]
	}
	return out
}
func (f *flatMachine) WriteMem(a uint16, d []byte) {
	for i, b := range d {
		f.mem[a+uint16(i)] = b
	}
}

const symText = "start\t\tEQU 08000H\nloop\t\tEQU 08006H\nscore\t\tEQU 09000H\nlives\t\tEQU 09004H\nface\t\tEQU 09010H\n"

func symEngine(t *testing.T) (*debug.Engine, *flatMachine, string) {
	t.Helper()
	m := &flatMachine{}
	copy(m.mem[0x8000:], []byte{0x21, 0x00, 0x90, 0x3A, 0x04, 0x90, 0x32, 0x00, 0x90, 0xC3, 0x06, 0x80})
	copy(m.mem[0x9000:], []byte{0x34, 0x12, 0x00, 0x00, 0x03})
	copy(m.mem[0x9020:], []byte("ZENZX\x00"))
	path := filepath.Join(t.TempDir(), "game.sym")
	if err := os.WriteFile(path, []byte(symText), 0o644); err != nil {
		t.Fatal(err)
	}
	return debug.NewEngine(m, debug.NewSymbols(), disasm.TargetZ80), m, path
}

func run(t *testing.T, e *debug.Engine, line string) string {
	t.Helper()
	c, err := ParseFor(e, line)
	if err != nil {
		t.Fatalf("%q: %v", line, err)
	}
	out, _, err := Exec(e, c)
	if err != nil {
		t.Fatalf("%q: %v", line, err)
	}
	return out
}

func runErr(e *debug.Engine, line string) error {
	c, err := ParseFor(e, line)
	if err != nil {
		return err
	}
	_, _, err = Exec(e, c)
	return err
}

// sym reads a symbol file, says how many names there are, and forgets them; a file that is not
// there is an error and changes nothing.
func TestSymReadsCountsAndForgets(t *testing.T) {
	e, _, path := symEngine(t)
	if out := run(t, e, "sym"); !strings.Contains(out, "no symbols") {
		t.Errorf("sym with none: %q", out)
	}
	if out := run(t, e, "sym "+path); !strings.Contains(out, "5 symbol(s) read") || e.SymbolCount() != 5 {
		t.Errorf("sym FILE: %q, %d in the engine", out, e.SymbolCount())
	}
	if out := run(t, e, "sym"); !strings.Contains(out, "5 symbol(s)") {
		t.Errorf("sym after reading: %q", out)
	}
	if err := runErr(e, "sym "+path+".missing"); err == nil || e.SymbolCount() != 5 {
		t.Errorf("a file that is not there: error %v, %d symbols", err, e.SymbolCount())
	}
	if out := run(t, e, "sym -"); !strings.Contains(out, "forgotten") || e.SymbolCount() != 0 {
		t.Errorf("sym -: %q, %d left", out, e.SymbolCount())
	}
}

// With symbols, a command takes a name where it takes an address; without them, and for what is
// not an address, a line parses as it always did.
func TestParseForTakesNamesForAddresses(t *testing.T) {
	e, _, path := symEngine(t)
	before, err := ParseFor(e, "break face") // no symbols yet: FACE is a hex number
	if err != nil || before.Addr != 0xFACE {
		t.Fatalf("with no symbols, break face is %04X (%v)", before.Addr, err)
	}
	if err := runErr(e, "break loop"); err == nil {
		t.Error("with no symbols, break loop was accepted")
	}
	run(t, e, "sym "+path)

	for _, c := range []struct {
		line string
		want Command
	}{
		{"break start", Command{Verb: VerbBreak, Addr: 0x8000, HasAddr: true}},
		{"break -loop", Command{Verb: VerbBreak, Addr: 0x8006, HasAddr: true, Delete: true}},
		{"watch lives", Command{Verb: VerbWatch, Addr: 0x9004, HasAddr: true}},
		{"run to loop", Command{Verb: VerbRunTo, Addr: 0x8006, HasAddr: true}},
		{"run loop", Command{Verb: VerbRunTo, Addr: 0x8006, HasAddr: true}},
		{"dis start 3", Command{Verb: VerbDis, Addr: 0x8000, HasAddr: true, Count: 3}},
		{"set (lives) 5", Command{Verb: VerbSet, IsMem: true, Addr: 0x9004, HasAddr: true, Value: 5, HasValue: true}},
		{"set HL score", Command{Verb: VerbSet, Reg: "HL", Value: 0x9000, HasValue: true}},
		{"break face", Command{Verb: VerbBreak, Addr: 0x9010, HasAddr: true}},  // the name comes first
		{"break $face", Command{Verb: VerbBreak, Addr: 0xFACE, HasAddr: true}}, // the number is still there
		{"break 8000", Command{Verb: VerbBreak, Addr: 0x8000, HasAddr: true}},
		{"break LOOP", Command{Verb: VerbBreak, Addr: 0x8006, HasAddr: true}},
		{"step 3", Command{Verb: VerbStep, Count: 3}},
	} {
		got, err := ParseFor(e, c.line)
		if err != nil {
			t.Errorf("%q: %v", c.line, err)
			continue
		}
		if got.Verb != c.want.Verb || got.Addr != c.want.Addr || got.HasAddr != c.want.HasAddr || got.Delete != c.want.Delete ||
			got.Reg != c.want.Reg || got.Value != c.want.Value || got.IsMem != c.want.IsMem || (c.want.Count != 0 && got.Count != c.want.Count) {
			t.Errorf("%q parsed as %+v, want %+v", c.line, got, c.want)
		}
	}
	if got, err := ParseFor(e, "mem score..lives"); err != nil || got.Addr != 0x9000 || got.Count != 5 {
		t.Errorf("mem score..lives: %+v %v", got, err)
	}
	if err := runErr(e, "break nothing"); err == nil {
		t.Error("a name there is no symbol for was accepted")
	}
	// Parse itself knows nothing of names.
	if _, err := Parse("break loop"); err == nil {
		t.Error("Parse took a name")
	}
}

// A disassembly with symbols has a label line before an instruction that has a name, and names
// in its operands; the line of the instruction itself keeps its shape.
func TestDisassemblyShowsLabels(t *testing.T) {
	e, _, path := symEngine(t)
	plain := run(t, e, "dis 8000 4")
	if strings.Contains(plain, ":") || len(strings.Split(plain, "\n")) != 4 {
		t.Fatalf("with no symbols:\n%s", plain)
	}
	run(t, e, "sym "+path)
	want := []string{
		" start:",
		" 8000  21 00 90     LD HL,0x9000",
		" 8003  3A 04 90     LD A,(lives)",
		" loop:",
		" 8006  32 00 90     LD (score),A",
		" 8009  C3 06 80     JP loop",
	}
	if got := run(t, e, "dis start 4"); got != strings.Join(want, "\n") {
		t.Errorf("dis start 4:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}
}

// view shows a variable: by address or by name, with a type, a name of its own and a group;
// lists them with their values; changes one that is there; and removes them.
func TestViewAddsListsChangesAndRemoves(t *testing.T) {
	e, m, path := symEngine(t)
	if out := run(t, e, "view"); !strings.Contains(out, "no views") {
		t.Errorf("view with none: %q", out)
	}
	run(t, e, "sym "+path)

	if out := run(t, e, "view score u16 hex"); !strings.Contains(out, "score") || !strings.Contains(out, "$1234") {
		t.Errorf("view score u16 hex: %q", out)
	}
	if out := run(t, e, "view 9004"); !strings.Contains(out, "lives") || !strings.HasSuffix(out, "= 3") {
		t.Errorf("view 9004 (which has a label): %q", out)
	}
	if out := run(t, e, "view 9020 asciiz as title in Game text"); !strings.Contains(out, "title") || !strings.Contains(out, `"ZENZX"`) {
		t.Errorf("view ... as title: %q", out)
	}
	if out := run(t, e, "view $9100 u32 bcd"); !strings.Contains(out, "$9100") || !strings.Contains(out, "00000000") {
		t.Errorf("view of an address with no name: %q", out)
	}
	if g, v := e.FindView("title"); v == nil || g.Name != "Game text" || v.Addr != 0x9020 {
		t.Fatal("title is not in the group Game text")
	}

	list := run(t, e, "view")
	for _, piece := range []string{" Variables:", " Game text:", "score", "u16 hex", "$1234", "lives", "u8 dec", "title", "asciiz", `"ZENZX"`, "$9100", "u32 bcd"} {
		if !strings.Contains(list, piece) {
			t.Errorf("the list has no %q:\n%s", piece, list)
		}
	}

	// a view there is: only what is mentioned changes
	run(t, e, "view score dec")
	if _, v := e.FindView("score"); v.Kind != debug.ViewWord || v.Base != debug.BaseDec || v.Addr != 0x9000 {
		t.Errorf("score after 'dec': %+v", *v)
	}
	run(t, e, "view title char 3")
	if g, v := e.FindView("title"); v.Kind != debug.ViewChars || v.Len != 3 || g.Name != "Game text" {
		t.Errorf("title after 'char 3': %+v in %s", *v, g.Name)
	}
	run(t, e, "view lives in Game text")
	if g, _ := e.FindView("lives"); g.Name != "Game text" {
		t.Errorf("lives is in %s after 'in Game text'", g.Name)
	}
	run(t, e, "view lives as men")
	if _, old := e.FindView("lives"); old != nil {
		t.Error("the old name is still there after 'as men'")
	}
	if g, v := e.FindView("men"); v == nil || g.Name != "Game text" || v.Addr != 0x9004 {
		t.Error("men is not where lives was")
	}
	if err := runErr(e, "view score as men"); err == nil {
		t.Error("two views were given one name")
	}

	// the value is read each time
	m.mem[0x9004] = 9
	if out := run(t, e, "view"); !strings.Contains(out, "= 9") {
		t.Errorf("the list does not follow the memory:\n%s", out)
	}

	// removing
	if err := runErr(e, "view -nothing"); err == nil {
		t.Error("removing a view that is not there is no error")
	}
	run(t, e, "view -men")
	run(t, e, "view -9000") // by address
	if _, v := e.FindView("score"); v != nil || e.ViewCount() != 2 {
		t.Errorf("after two removals there are %d views", e.ViewCount())
	}
	if out := run(t, e, "view -"); !strings.Contains(out, "2 view(s) removed") || e.ViewCount() != 0 {
		t.Errorf("view -: %q, %d left", out, e.ViewCount())
	}

	for _, bad := range []string{"view nothing", "view 9000 u16 purple", "view 9000 char 99", "view 9000 as"} {
		if err := runErr(e, bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if e.ViewCount() != 0 {
		t.Errorf("a refused command left %d views", e.ViewCount())
	}
}

// The help names the new commands.
func TestHelpNamesSymAndView(t *testing.T) {
	e, _, _ := symEngine(t)
	help := run(t, e, "help")
	for _, piece := range []string{"sym FILE", "view ADDR", "symbol's name", "asciiz"} {
		if !strings.Contains(help, piece) {
			t.Errorf("the help has no %q", piece)
		}
	}
}

// A view address over 64K is refused, not truncated (mem 12345 is 0x12345, out of range).
func TestOperandRefusesOver64K(t *testing.T) {
	for _, line := range []string{"mem 12345", "break 1FFFF", "watch #70000"} {
		if _, err := Parse(line); err == nil {
			t.Errorf("%q was accepted; want an out-of-range error", line)
		}
	}
}

// A view made from a symbol records the symbol it was made from, so it can follow a later sym;
// one made from a bare address does not.
func TestViewRecordsItsSymbol(t *testing.T) {
	e, _, path := symEngine(t)
	if _, err := execSym(e, []string{path}); err != nil {
		t.Fatal(err)
	}
	if _, err := execView(e, []string{"score"}); err != nil { // score is a symbol at 0x9000
		t.Fatal(err)
	}
	if _, err := execView(e, []string{"9020", "asciiz", "as", "raw"}); err != nil {
		t.Fatal(err)
	}
	if _, v := e.FindView("score"); v == nil || v.Symbol != "score" {
		t.Errorf("the named view's Symbol is %q, want score", symbolOf(e, "score"))
	}
	if _, v := e.FindView("raw"); v == nil || v.Symbol != "" {
		t.Errorf("a bare-address view recorded a symbol %q", symbolOf(e, "raw"))
	}
}

func symbolOf(e *debug.Engine, name string) string {
	if _, v := e.FindView(name); v != nil {
		return v.Symbol
	}
	return "<none>"
}

// A stop line refused on its value leaves the view exactly as it was -- no view half-made, no
// condition on a view that was already there.
func TestRefusedStopLeavesNothingBehind(t *testing.T) {
	e, _, path := symEngine(t)
	execSym(e, []string{path})

	// (a) a brand-new view named by a refused stop must not survive.
	before := e.ViewCount()
	if _, err := execStop(e, []string{"score", ">=", "notanumber"}); err == nil {
		t.Fatal("a stop with a bad value was accepted")
	}
	if e.ViewCount() != before {
		t.Errorf("a refused stop left a view behind: %d -> %d", before, e.ViewCount())
	}
	if _, v := e.FindView("score"); v != nil {
		t.Error("the view the refused stop named was created anyway")
	}

	// (b) a stop refused on an existing view must not arm or alter it.
	if _, err := execView(e, []string{"score", "u16"}); err != nil {
		t.Fatal(err)
	}
	_, v0 := e.FindView("score")
	saved := *v0
	if _, err := execStop(e, []string{"score", ">=", "nope"}); err == nil {
		t.Fatal("a stop with a bad value was accepted on an existing view")
	}
	_, v1 := e.FindView("score")
	if v1 == nil || v1.Stop.Armed() || v1.Addr != saved.Addr || v1.Kind != saved.Kind {
		t.Errorf("a refused stop changed the existing view: %+v, was %+v", v1, saved)
	}
}

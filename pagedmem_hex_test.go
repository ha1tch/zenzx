// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ha1tch/zenzx/pkg/debug"
	"github.com/ha1tch/zenzx/pkg/debugcmd"
)

// debugErr runs a debugger line and returns what it said and the error, if any.
func debugErr(t *testing.T, zx *ZenZX, line string) (string, error) {
	t.Helper()
	cmd, err := debugcmd.ParseFor(zx.Engine(), line)
	if err != nil {
		return "", err
	}
	out, _, err := debugcmd.Exec(zx.Engine(), cmd)
	return out, err
}

func nextMachine() *ZenZX {
	zx := NewZenZX(AudioBackendOto)
	zx.memory.EnableNext()
	return zx
}

func bankMachine() *ZenZX {
	zx := NewZenZX(AudioBackendOto)
	zx.memory.Enable128K()
	zx.is128K = true
	zx.memory.SetPaging(0)
	return zx
}

// A page is written as an address is: hex by default, $ and 0x the same, # for decimal. A Next
// has 224 pages, 0 to DF, which is the reason.
func TestDebuggerPageNumbersAreHex(t *testing.T) {
	zx := nextMachine()
	if err := zx.memory.PokePage(0x20, 0x0010, []byte{0xAB}); err != nil { // page 32
		t.Fatal(err)
	}
	for _, p := range []string{"20", "$20", "0x20", "#32"} {
		out, err := debugErr(t, zx, "mem "+p+":0010 1")
		if err != nil || !strings.HasPrefix(out, " 20:0010  AB") {
			t.Errorf("mem %s:0010: %q, %v", p, out, err)
		}
	}
	// the highest page is DF, and the next is not there
	if _, err := debugErr(t, zx, "mem DF:0000 1"); err != nil {
		t.Errorf("page DF: %v", err)
	}
	if _, err := debugErr(t, zx, "mem E0:0000 1"); err == nil || !strings.Contains(err.Error(), "no page E0: the pages are 0 to DF") {
		t.Errorf("page E0: %v", err)
	}
	// a bank number is hex too, and a decimal page that is not a number is said so
	if _, err := debugErr(t, zx, "mem #224:0000 1"); err == nil || !strings.Contains(err.Error(), "no page E0") {
		t.Errorf("#224: %v", err)
	}
	if _, err := debugErr(t, zx, "mem G1:0000 1"); err == nil || !strings.Contains(err.Error(), "not a number") {
		t.Errorf("G1: %v", err)
	}
	if got := debug.FormatPagedAddr(0xDF, 0x1FFF); got != "DF:1FFF" {
		t.Errorf("FormatPagedAddr = %q", got)
	}
}

// The debugger asks the machine how big a page is: 16K on a 128K, 8K on a Next. An offset past
// the end, a run that would cross it and a listing that would run on from it are each said, not
// read as the bytes of the page that happens to follow, or as padding.
func TestDebuggerKnowsThePageSize(t *testing.T) {
	bank := bankMachine()
	next := nextMachine()
	for _, c := range []struct {
		name string
		zx   *ZenZX
		size int
		word string
		last string // the last page
	}{{"128K", bank, 0x4000, "bank", "7"}, {"Next", next, 0x2000, "page", "DF"}} {
		e := c.zx.Engine()
		if e.PageSize() != c.size {
			t.Errorf("%s: PageSize %04X, want %04X", c.name, e.PageSize(), c.size)
		}
		end := c.size - 1
		// the last byte is there, the one after is not
		if _, err := debugErr(t, c.zx, "mem 1:"+hex4(end)+" 1"); err != nil {
			t.Errorf("%s: the last byte of a %s: %v", c.name, c.word, err)
		}
		if _, err := debugErr(t, c.zx, "mem 1:"+hex4(c.size)+" 1"); err == nil || !strings.Contains(err.Error(), "past the end of "+c.word+" 1") {
			t.Errorf("%s: one past the end: %v", c.name, err)
		}
		// a dump runs on into the next page, each row labelled with the page it is in
		out, err := debugErr(t, c.zx, "mem 1:"+hex4(c.size-8)+" 16")
		if err != nil || !strings.Contains(out, " 1:"+hex4(c.size-8)) || !strings.Contains(out, " 2:0000") || strings.Contains(out, ":"+hex4(c.size)) {
			t.Errorf("%s: a dump over the end of a page:\n%s (%v)", c.name, out, err)
		}
		// and stops at the end of the last page
		out, err = debugErr(t, c.zx, "mem "+c.last+":"+hex4(c.size-8)+" 16")
		if err != nil || !strings.Contains(out, "ends here: 8 of 16 bytes") || strings.Contains(out, ":"+hex4(c.size)) {
			t.Errorf("%s: a dump over the end of the last page:\n%s (%v)", c.name, out, err)
		}
		// code does not run on from a page into the next
		out, err = debugErr(t, c.zx, "dis 1:"+hex4(c.size-2)+" 4")
		if err != nil || !strings.Contains(out, c.word+" 1 ends here ("+hex4(end)+" is its last byte)") || strings.Contains(out, ":"+hex4(c.size)) {
			t.Errorf("%s: a listing over the end of a page:\n%s (%v)", c.name, out, err)
		}
		// a number that would straddle the end is refused; one that fits is not
		if _, err := debugErr(t, c.zx, "view 1:"+hex4(end)+" u16"); err == nil || !strings.Contains(err.Error(), "would pass the end of "+c.word+" 1") {
			t.Errorf("%s: a u16 on the last byte: %v", c.name, err)
		}
		if _, err := debugErr(t, c.zx, "view 1:"+hex4(end-1)+" u16"); err != nil {
			t.Errorf("%s: a u16 on the last two bytes: %v", c.name, err)
		}
		if _, err := debugErr(t, c.zx, "view 1:"+hex4(end-3)+" char 8"); err == nil {
			t.Errorf("%s: eight characters from 4 bytes before the end are accepted", c.name)
		}
	}
	// an offset that is the end of a 128K's bank is in a Next's next page, not in the same one
	if _, err := debugErr(t, bank, "mem 1:2000 1"); err != nil {
		t.Errorf("0x2000 in a 128K's bank: %v", err)
	}
	if _, err := debugErr(t, next, "mem 1:2000 1"); err == nil {
		t.Errorf("0x2000 in a Next's 8K page is accepted")
	}
}

func hex4(v int) string {
	const digits = "0123456789ABCDEF"
	return string([]byte{digits[v>>12&15], digits[v>>8&15], digits[v>>4&15], digits[v&15]})
}

// The loaders read their target as the debugger does: one parser, so a page is the same number in
// -binpage, in the bin verb and in PAGE:ADDR, and the address may carry the page.
func TestLoadTargetIsReadAsTheDebuggerReadsIt(t *testing.T) {
	for _, c := range []struct {
		addr, page string
		wantPage   int
		wantAddr   uint16
	}{
		{"8000", "", -1, 0x8000},
		{"0010", "6", 6, 0x0010},
		{"6:0010", "", 6, 0x0010},
		{"6:0010", "6", 6, 0x0010},
		{"20:1FF0", "", 0x20, 0x1FF0},
		{"$20:$1FF0", "", 0x20, 0x1FF0},
		{"#32:0010", "", 32, 0x0010},
		{"0010", "DF", 0xDF, 0x0010},
		{"0010", "#223", 223, 0x0010},
	} {
		page, addr, err := ParseLoadTarget(c.addr, c.page)
		if err != nil || page != c.wantPage || addr != c.wantAddr {
			t.Errorf("ParseLoadTarget(%q, %q) = %d, %04X, %v; want %d, %04X", c.addr, c.page, page, addr, err, c.wantPage, c.wantAddr)
		}
	}
	for _, c := range [][2]string{{"6:0010", "7"}, {"G:0010", ""}, {"6:xyz", ""}, {"10000", ""}, {"0010", "bank"}} {
		if _, _, err := ParseLoadTarget(c[0], c[1]); err == nil {
			t.Errorf("ParseLoadTarget(%q, %q) is accepted", c[0], c[1])
		}
	}
}

// The bin verb takes PAGE:ADDR as the debugger does, with no start unless one is given, and the
// old form, a page as its fourth word, still means the same.
func TestScriptBinTakesAPageAsTheDebuggerDoes(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "patch.bin")
	if err := os.WriteFile(file, []byte{0x11, 0x22, 0x33}, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"0 bin " + file + " 6:0100",
		"0 bin " + file + " 0100 -1 6",
		"0 bin " + file + " 0100 -1 #6",
	} {
		zx := bankMachine()
		zx.cpu.PC = 0x1234
		script, err := parseScript(bufio.NewScanner(strings.NewReader(line+"\n")), "t.zen")
		if err != nil {
			t.Fatal(err)
		}
		s := NewScheduler(script, ScheduleConfig{})
		s.Tick(zx)
		got, _ := zx.memory.PeekPage(6, 0x0100, 3)
		if string(got) != "\x11\x22\x33" || zx.cpu.PC != 0x1234 {
			t.Errorf("%s: bank 6 holds % X, PC %04X", line, got, zx.cpu.PC)
		}
	}
}

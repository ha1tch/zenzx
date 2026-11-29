//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ha1tch/zendis/pkg/disasm"
)

// hudOn is an open HUD attached to a machine of a model, with no window.
func hudOn(t *testing.T, model string) (*debugHUD, *ZenZX) {
	t.Helper()
	zx := machineOf(t, model)
	h := openTestHUD()
	h.sessions = map[*ZenZX]*hudSession{}
	h.AttachMachine(zx, "")
	return h, zx
}

// transcriptSince is the lines the transcript gained after the first n, joined.
func transcriptSince(h *debugHUD, n int) string {
	return strings.Join(h.cur.scroll[n:], "\n")
}

// The debugger of a Spectrum Next disassembles the Z80N's instructions; that of any other model
// does not; and a machine that becomes a Next while its debugger is there is disassembled as one
// from the next command on, and back again.
func TestHUDDisassemblesZ80NOnANext(t *testing.T) {
	nextreg := []byte{0xED, 0x91, 0x07, 0x03} // NEXTREG 0x07,0x03
	for _, c := range []struct {
		model string
		z80n  bool
	}{{"next", true}, {"48k", false}, {"128k", false}} {
		h, zx := hudOn(t, c.model)
		if got := hudTargetFor(zx) == disasm.TargetZ80N; got != c.z80n {
			t.Errorf("%s: Z80N is %v, want %v", c.model, got, c.z80n)
		}
		if got := h.engine().Target() == disasm.TargetZ80N; got != c.z80n {
			t.Errorf("%s: the engine was made with Z80N %v, want %v", c.model, got, c.z80n)
		}
		zx.Debug().WriteMem(0x8000, nextreg)
		h.run("dis 0x8000 1")
		if got := strings.Contains(transcriptSince(h, 0), "NEXTREG"); got != c.z80n {
			t.Errorf("%s: NEXTREG in the disassembly is %v, want %v:\n%s", c.model, got, c.z80n, transcriptSince(h, 0))
		}
	}

	// a machine that changes model under its debugger
	h, zx := hudOn(t, "48k")
	zx.Debug().WriteMem(0x8000, nextreg)
	zx.memory.isNext = true
	n := len(h.cur.scroll)
	h.run("dis 0x8000 1")
	if !strings.Contains(transcriptSince(h, n), "NEXTREG") {
		t.Errorf("after the machine became a Next:\n%s", transcriptSince(h, n))
	}
	zx.memory.isNext = false
	n = len(h.cur.scroll)
	h.run("dis 0x8000 1")
	if strings.Contains(transcriptSince(h, n), "NEXTREG") {
		t.Errorf("after the machine stopped being a Next:\n%s", transcriptSince(h, n))
	}
}

// In the HUD, sym reads a symbol file for the machine it is attached to; then a name is taken
// where an address goes, the disassembly has labels and names, and each machine has its own
// symbols. A label line is left in the text colour, and so is a name among the operands.
func TestHUDSymbols(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game.sym")
	sym := "start\t\tEQU 08000H\nloop\t\tEQU 08006H\nscore\t\tEQU 09000H\n"
	if err := os.WriteFile(path, []byte(sym), 0o644); err != nil {
		t.Fatal(err)
	}
	h, zx := hudOn(t, "48k")
	// 8000 LD HL,0x9000; 8003 NOP x3; 8006 LD (0x9000),A; 8009 JP 0x8006
	zx.Debug().WriteMem(0x8000, []byte{0x21, 0x00, 0x90, 0x00, 0x00, 0x00, 0x32, 0x00, 0x90, 0xC3, 0x06, 0x80})

	h.run("break loop")
	if last := h.cur.scroll[len(h.cur.scroll)-1]; !strings.Contains(last, "error") {
		t.Errorf("with no symbols, break loop said %q", last)
	}
	h.run("sym " + path)
	if last := h.cur.scroll[len(h.cur.scroll)-1]; !strings.Contains(last, "3 symbol(s) read") {
		t.Fatalf("sym FILE said %q", last)
	}
	h.run("break loop")
	if bs := h.engine().Breaks(); len(bs) != 1 || bs[0].Addr != 0x8006 {
		t.Errorf("break loop armed %+v", bs)
	}
	n := len(h.cur.scroll)
	h.run("dis start 6")
	got := transcriptSince(h, n)
	for _, piece := range []string{" start:", " loop:", "LD (score),A", "JP loop", "LD HL,0x9000"} {
		if !strings.Contains(got, piece) {
			t.Errorf("the disassembly has no %q:\n%s", piece, got)
		}
	}
	// run to a name: the program counter gets there
	zx.Debug().SetPC(0x8000)
	h.run("run to loop")
	if pc := zx.Debug().PC(); pc != 0x8006 {
		t.Errorf("run to loop stopped at %04X", pc)
	}

	// how the lines are coloured
	if spans := hudSpans(" loop:"); len(spans) != 1 || spans[0].ink != inkText {
		t.Errorf("a label line is cut as %+v", spans)
	}
	spans := hudSpans(" 8006  32 00 90     LD (score),A")
	if inkOf(t, spans, "score") != inkText || inkOf(t, spans, "LD") != inkMnemonic || spans[len(spans)-1].ink != inkRegister {
		t.Errorf("an instruction with a name is cut as %+v", spans)
	}

	// another machine has none of these names
	other := machineOf(t, "48k")
	h.AttachMachine(other, "")
	if h.engine().SymbolCount() != 0 {
		t.Error("a second machine has the first one's symbols")
	}
	h.AttachMachine(zx, "")
	if h.engine().SymbolCount() != 3 {
		t.Error("the first machine lost its symbols")
	}
}

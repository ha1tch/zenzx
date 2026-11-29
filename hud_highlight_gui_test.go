//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"strings"
	"testing"

	"github.com/ha1tch/zenui"

	"github.com/ha1tch/zenzx/pkg/debug"
	"github.com/ha1tch/zenzx/pkg/debugcmd"
)

func spansText(spans []hudSpan) string {
	var b strings.Builder
	for _, s := range spans {
		b.WriteString(s.text)
	}
	return b.String()
}

// inkOf is the ink of the run that holds the first occurrence of piece, which must lie whole
// within one run.
func inkOf(t *testing.T, spans []hudSpan, piece string) hudInk {
	t.Helper()
	for _, s := range spans {
		if strings.Contains(s.text, piece) {
			return s.ink
		}
	}
	t.Fatalf("%q is not within one run of %+v", piece, spans)
	return inkText
}

// A line of a disassembly, as the shared renderer writes it, is cut into the address, the
// bytes, the mnemonic, and the operands' registers and numbers, with the punctuation left as
// text; and the runs joined are the line.
func TestHUDSpansOfADisassembly(t *testing.T) {
	text := debugcmd.RenderDisasm([]debug.Instruction{
		{Addr: 0x0000, Bytes: []byte{0xF3}, Mnemonic: "DI"},
		{Addr: 0x0002, Bytes: []byte{0x11, 0xFF, 0xFF}, Mnemonic: "LD", Operands: "DE,0xFFFF"},
		{Addr: 0x0008, Bytes: []byte{0x2A, 0x5D, 0x5C}, Mnemonic: "LD", Operands: "HL,(0x5C5D)"},
		{Addr: 0x1234, Bytes: []byte{0xDD, 0xCB, 0x05, 0x46}, Mnemonic: "BIT", Operands: "0,(IX+5)"},
		{Addr: 0x2000, Bytes: []byte{0x20, 0xFE}, Mnemonic: "JR", Operands: "NZ,0x2000"},
		{Addr: 0x3000, Bytes: []byte{0x08}, Mnemonic: "EX", Operands: "AF,AF'"},
		{Addr: 0x4000, Bytes: []byte{0xCD, 0x00, 0x80}, Mnemonic: "CALL", Operands: "start"},
	})
	lines := strings.Split(text, "\n")
	for _, ln := range lines {
		spans := hudSpans(ln)
		if got := spansText(spans); got != ln {
			t.Errorf("the runs of %q join to %q", ln, got)
		}
		if len(spans) < 4 {
			t.Errorf("%q was not taken for a line of a disassembly: %+v", ln, spans)
		}
	}
	for _, c := range []struct {
		line  int
		piece string
		ink   hudInk
	}{
		{0, "0000", inkAddress}, {0, "F3", inkBytes}, {0, "DI", inkMnemonic},
		{1, "11 FF FF", inkBytes}, {1, "LD", inkMnemonic}, {1, "DE", inkRegister}, {1, "0xFFFF", inkNumber}, {1, ",", inkText},
		{2, "HL", inkRegister}, {2, "0x5C5D", inkNumber}, {2, ",(", inkText}, {2, ")", inkText},
		{3, "DD CB 05 46", inkBytes}, {3, "BIT", inkMnemonic}, {3, "IX", inkRegister},
		{4, "JR", inkMnemonic}, {4, "NZ", inkRegister}, {4, "0x2000", inkNumber},
		{5, "AF'", inkRegister},
		{6, "CALL", inkMnemonic}, {6, "start", inkText},
	} {
		if got := inkOf(t, hudSpans(lines[c.line]), c.piece); got != c.ink {
			t.Errorf("line %d (%q): %q is in ink %d, want %d", c.line, lines[c.line], c.piece, got, c.ink)
		}
	}
	// (IX+5): the displacement is a number of its own, and the bracket after it is text
	last := hudSpans(lines[3])
	if n := len(last); n < 2 || last[n-2] != (hudSpan{"5", inkNumber}) || last[n-1] != (hudSpan{")", inkText}) {
		t.Errorf("(IX+5) does not end in a number and a bracket: %+v", last)
	}
}

// A line of a memory dump has its address dimmed and its bytes in the machine code's ink, the
// characters beside them left as text; a short last row is still a row of the dump.
func TestHUDSpansOfAMemoryDump(t *testing.T) {
	data := []byte{0xF3, 0xAF, 0x11, 0xFF, 0xFF, 0xC3, 0xCB, 0x11, 0x2A, 0x5D, 'A'}
	for _, ln := range strings.Split(debugcmd.RenderMem(0x4000, data), "\n") {
		spans := hudSpans(ln)
		if got := spansText(spans); got != ln {
			t.Errorf("the runs of %q join to %q", ln, got)
		}
		if len(spans) != 5 || spans[1].ink != inkAddress || spans[3].ink != inkBytes || spans[4].ink != inkText {
			t.Errorf("%q is cut as %+v", ln, spans)
		}
		for _, s := range spans {
			if s.ink == inkMnemonic || s.ink == inkRegister || s.ink == inkNumber {
				t.Errorf("%q: a dump has %q in an instruction's ink", ln, s.text)
			}
		}
	}
}

// Every other line of a transcript is left alone: one run of text.
func TestHUDSpansLeaveOtherLinesAlone(t *testing.T) {
	for _, ln := range []string{
		"", "> dis 0 6", "> mem 4000", " stopped: 1 step(s) done",
		" PC=1600  SP=FF4C  AF=005C  BC=174B  DE=0006  HL=107F",
		" IX=0000  IY=5C3A  IR=3F59  F=[.Z.H3P..]  (EI)  cyc=17123219",
		" breakpoint @8000", " 2 breakpoint(s):", "  @8000", " error: unknown command \"x\" (try 'help')",
		"  mem ADDR [LEN] | mem ADDR..END       hex+ASCII memory dump (default 64)",
		" target=Z80  PC=1600  cyc=1  breaks=0  watches=0  last=x",
	} {
		if spans := hudSpans(ln); len(spans) != 1 || spans[0].ink != inkText || spans[0].text != ln {
			t.Errorf("%q is cut as %+v", ln, spans)
		}
	}
}

// The choice has a word in the settings for each of its values, reads back from it, and gives
// a palette for a flavour and none for off; the flavours differ, and none of their inks is the
// text colour.
func TestHUDColoursChoice(t *testing.T) {
	text := zenui.Colour{R: 0xe0, G: 0xe0, B: 0xe8, A: 0xff}
	if len(hudColoursNames) != len(hudColoursWords) {
		t.Fatal("the names Preferences shows and the settings words differ in number")
	}
	seen := map[hudPalette]hudColours{}
	for i, w := range hudColoursWords {
		c := hudColours(i)
		if c.String() != w || parseHudColours(w, hudColoursOff) != c && c != hudColoursOff {
			t.Errorf("%q does not read back as choice %d", w, i)
		}
		p, ok := c.palette(text)
		if c == hudColoursOff {
			if ok {
				t.Error("off has a palette")
			}
			continue
		}
		if !ok {
			t.Errorf("%s has no palette", w)
			continue
		}
		if p[inkText] != text {
			t.Errorf("%s: text is %v, not the HUD's own", w, p[inkText])
		}
		for ink := inkAddress; ink < hudInkCount; ink++ {
			if p[ink] == text || p[ink].A != 0xff || p[ink] == (zenui.Colour{A: 0xff}) {
				t.Errorf("%s: ink %d is %v", w, ink, p[ink])
			}
		}
		if other, dup := seen[p]; dup {
			t.Errorf("%s has the colours of choice %d", w, other)
		}
		seen[p] = c
	}
	if parseHudColours("latte", hudColoursMocha) != hudColoursMocha || parseHudColours("", hudColoursOff) != hudColoursOff {
		t.Error("an unknown word does not read as the default")
	}
}

// machineHUD is an open HUD attached to a machine, with no window.
func machineHUD(t *testing.T) (*debugHUD, *ZenZX) {
	t.Helper()
	_, zx := newTestBar(t, nil, "")
	h := openTestHUD()
	h.sessions = map[*ZenZX]*hudSession{}
	h.AttachMachine(zx, "")
	return h, zx
}

func centreOf(r zenui.Rect) (int, int) { return r.X + r.W/2, r.Y + r.H/2 }

// The row has three buttons, each with a picture, a word and a command the debugger knows; the
// pointer over one lights it and no other, and away from them lights none.
func TestHUDButtonsAreRunStepAndReset(t *testing.T) {
	const screenW, screenH = 800, 600
	h, _ := machineHUD(t)
	sprites := parseTransportSprites()
	rects := h.buttonRects(screenH)
	if len(hudButtons) != 3 || len(rects) != 3 {
		t.Fatalf("%d buttons, %d faces", len(hudButtons), len(rects))
	}
	for i, b := range hudButtons {
		if _, ok := sprites[b.sprite]; !ok {
			t.Errorf("button %q has no picture %q", b.label, b.sprite)
		}
		if _, err := debugcmd.Parse(b.command); err != nil || b.label == "" {
			t.Errorf("button %q: command %q: %v", b.label, b.command, err)
		}
		if i > 0 && rects[i].X < rects[i-1].X+rects[i-1].W {
			t.Errorf("button %d overlaps the one before it: %+v %+v", i, rects[i-1], rects[i])
		}
		if rects[i].Y < h.panelTopY(screenH) {
			t.Errorf("button %d is above the panel", i)
		}
		x, y := centreOf(rects[i])
		if !h.UpdatePointer(zenui.Input{MouseX: x, MouseY: y}, screenW, screenH) || h.hotButton != b.sprite {
			t.Errorf("the pointer over %q lit %q", b.label, h.hotButton)
		}
	}
	if len(h.cur.scroll) != 0 {
		t.Errorf("hovering wrote to the transcript: %q", h.cur.scroll)
	}
	if h.UpdatePointer(zenui.Input{MouseX: screenW - 5, MouseY: screenH - 5}, screenW, screenH) || h.hotButton != "" {
		t.Errorf("the pointer away from the buttons lit %q", h.hotButton)
	}
}

// A press on Step runs step, as typing it does: one instruction is executed and the transcript
// has the command and its answer. Reset puts the machine back at address 0. A press while the
// panel is still sliding, or with the debugger closed, does nothing.
func TestHUDButtonPressRunsItsCommand(t *testing.T) {
	const screenW, screenH = 800, 600
	h, zx := machineHUD(t)
	press := func(sprite string) {
		t.Helper()
		for i, b := range hudButtons {
			if b.sprite == sprite {
				x, y := centreOf(h.buttonRects(screenH)[i])
				if !h.UpdatePointer(zenui.Input{MouseX: x, MouseY: y, MousePressed: true, MouseDown: true}, screenW, screenH) {
					t.Fatalf("the press on %q was not taken", b.label)
				}
				h.UpdatePointer(zenui.Input{MouseX: x, MouseY: y}, screenW, screenH) // the button comes up
				return
			}
		}
		t.Fatalf("no button %q", sprite)
	}

	before := zx.Debug().Regs().Cycles
	press("step")
	if after := zx.Debug().Regs().Cycles; after <= before {
		t.Errorf("Step executed nothing: cycles %d then %d", before, after)
	}
	if n := len(h.cur.scroll); n < 2 || h.cur.scroll[0] != "> step" || !strings.Contains(h.cur.scroll[1], "stopped:") {
		t.Errorf("after Step the transcript is %q", h.cur.scroll)
	}
	typed, _ := machineHUD(t)
	typed.input = []rune("step")
	typed.submit()
	if len(typed.cur.scroll) == 0 || typed.cur.scroll[0] != h.cur.scroll[0] || len(typed.cur.scroll) != len(h.cur.scroll) {
		t.Errorf("typed, step leaves %q; pressed, %q", typed.cur.scroll, h.cur.scroll)
	}

	for i := 0; i < 5; i++ {
		press("step")
	}
	if zx.Debug().PC() == 0 {
		t.Fatal("six steps from reset left the machine at address 0")
	}
	press("recycle")
	if pc := zx.Debug().PC(); pc != 0 {
		t.Errorf("after Reset the machine is at %04X", pc)
	}
	if last := h.cur.scroll[len(h.cur.scroll)-1]; !strings.Contains(last, "reset") {
		t.Errorf("after Reset the transcript ends %q", last)
	}

	// not while it slides, and not closed
	lines := len(h.cur.scroll)
	x, y := centreOf(h.buttonRects(screenH)[1])
	h.anim = 0.5
	if h.UpdatePointer(zenui.Input{MouseX: x, MouseY: y, MousePressed: true, MouseDown: true}, screenW, screenH) {
		t.Error("a press was taken while the panel was sliding")
	}
	h.anim = 1
	h.Close()
	if h.hotButton != "" {
		t.Error("closing left a button lit")
	}
	h.settle()
	if h.UpdatePointer(zenui.Input{MouseX: x, MouseY: y, MousePressed: true, MouseDown: true}, screenW, screenH) || len(h.cur.scroll) != lines {
		t.Error("a press was taken with the debugger closed")
	}
}

// Run runs to a breakpoint, as typing run does.
func TestHUDRunButtonStopsAtABreakpoint(t *testing.T) {
	const screenW, screenH = 800, 600
	h, zx := machineHUD(t)
	h.run("break 0x11CB") // an address ahead of the machine, which starts at 0
	x, y := centreOf(h.buttonRects(screenH)[0])
	h.UpdatePointer(zenui.Input{MouseX: x, MouseY: y, MousePressed: true, MouseDown: true}, screenW, screenH)
	if pc := zx.Debug().PC(); pc != 0x11CB {
		t.Errorf("Run stopped at %04X, not at the breakpoint", pc)
	}
	joined := strings.Join(h.cur.scroll, "\n")
	if !strings.Contains(joined, "> run") || !strings.Contains(joined, "breakpoint") {
		t.Errorf("after Run the transcript is %q", h.cur.scroll)
	}
}

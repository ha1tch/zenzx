//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"os"
	"runtime"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/ha1tch/zenui"
)

// TestGLDebuggerColoursAndButtons opens a window and draws the debugger, open, with a
// disassembly and a memory dump in its transcript. With the highlighting off, none of the
// palette's colours is in the panel; with each flavour, all five of that flavour's are. Then the
// pointer is put over each button of the row: its face is drawn in the lit colour and the others
// are not.
//
// Dormant guard G-37 (docs/KNOWN_ISSUES.md): it opens a window.
//
//	DISPLAY=:99 LIBGL_ALWAYS_SOFTWARE=1 ZENZX_GL_TESTS=1 go test -run TestGLDebuggerColours -v .
func TestGLDebuggerColoursAndButtons(t *testing.T) {
	if os.Getenv("ZENZX_GL_TESTS") == "" {
		t.Skip("ZENZX_GL_TESTS is not set: this test opens a window (dormant guard G-37)")
	}
	runtime.LockOSThread() // not unlocked: the window's cleanup below runs after this function
	rl.SetTraceLogLevel(rl.LogNone)
	rl.InitWindow(1000, 700, "ZenZX debugger colours")
	t.Cleanup(rl.CloseWindow)
	w, h := int(rl.GetScreenWidth()), int(rl.GetScreenHeight())

	_, zx := newTestBar(t, nil, "")
	hud, err := newDebugHUD(zx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { hud.text.Unload() }) // before the window closes
	hud.open()
	hud.settle()
	// LD DE,0xFFFF; LD HL,(0x5C5D); XOR A: a register and a number to colour, whatever the ROM is
	zx.Debug().WriteMem(0x8000, []byte{0x11, 0xFF, 0xFF, 0x2A, 0x5D, 0x5C, 0xAF})
	hud.run("dis 0x8000 3")
	hud.run("mem 0 16")

	// the colours in the panel, as a set
	panel := func() map[zenui.Colour]bool {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		hud.Draw(w, h)
		rl.DrawRenderBatchActive()
		img := rl.LoadImageFromScreen()
		rl.EndDrawing()
		cols := rl.LoadImageColors(img)
		rl.UnloadImage(img)
		seen := map[zenui.Colour]bool{}
		for y := hud.panelTopY(h); y < h; y++ {
			for x := 0; x < w; x++ {
				c := cols[y*w+x]
				seen[zenui.Colour{R: c.R, G: c.G, B: c.B, A: 0xff}] = true
			}
		}
		return seen
	}

	hud.SetColours(hudColoursOff)
	plain := panel()
	for c := hudColoursMocha; c <= hudColoursFrappe; c++ {
		p, ok := c.palette(hud.theme.Text)
		if !ok {
			t.Fatalf("%s has no palette", c)
		}
		for ink := inkAddress; ink < hudInkCount; ink++ {
			if plain[p[ink]] {
				t.Errorf("highlighting off: the panel has %s's ink %d in it", c, ink)
			}
		}
		hud.SetColours(c)
		seen := panel()
		for ink := inkAddress; ink < hudInkCount; ink++ {
			if !seen[p[ink]] {
				t.Errorf("%s: ink %d (%v) is not in the panel", c, ink, p[ink])
			}
		}
		if !seen[hud.theme.Text] {
			t.Errorf("%s: nothing is left in the text colour", c)
		}
	}

	// the buttons: the one under the pointer is lit
	th := hud.theme
	faceColour := func(r zenui.Rect) zenui.Colour {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		hud.Draw(w, h)
		rl.DrawRenderBatchActive()
		img := rl.LoadImageFromScreen()
		rl.EndDrawing()
		cols := rl.LoadImageColors(img)
		rl.UnloadImage(img)
		c := cols[(r.Y+1)*w+r.X+1] // a corner of the face, clear of the picture
		return zenui.Colour{R: c.R, G: c.G, B: c.B, A: 0xff}
	}
	rects := hud.buttonRects(h)
	for i, b := range hudButtons {
		x, y := centreOf(rects[i])
		if !hud.UpdatePointer(zenui.Input{MouseX: x, MouseY: y}, w, h) {
			t.Fatalf("the pointer over %s was not taken", b.label)
		}
		for j, other := range hudButtons {
			want := th.Button
			if j == i {
				want = th.ButtonHot
			}
			if got := faceColour(rects[j]); got != want {
				t.Errorf("pointer over %s: the face of %s is %v, want %v", b.label, other.label, got, want)
			}
		}
	}
}

// TestGLDebuggerLineSpacing opens a window and draws the debugger, open, with five lines in its
// transcript, at several settings of the line spacing: the first line stays where it is, and the
// last is lower by four times the pixels added, one for each line that comes before it.
//
// Part of dormant guard G-37 (docs/KNOWN_ISSUES.md): it opens a window.
//
//	DISPLAY=:99 LIBGL_ALWAYS_SOFTWARE=1 ZENZX_GL_TESTS=1 go test -run TestGLDebuggerLineSpacing -v .
func TestGLDebuggerLineSpacing(t *testing.T) {
	if os.Getenv("ZENZX_GL_TESTS") == "" {
		t.Skip("ZENZX_GL_TESTS is not set: this test opens a window (dormant guard G-37)")
	}
	runtime.LockOSThread() // not unlocked: the window's cleanup below runs after this function
	rl.SetTraceLogLevel(rl.LogNone)
	rl.InitWindow(1000, 700, "ZenZX debugger line spacing")
	t.Cleanup(rl.CloseWindow)
	w, h := int(rl.GetScreenWidth()), int(rl.GetScreenHeight())

	_, zx := newTestBar(t, nil, "")
	hud, err := newDebugHUD(zx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { hud.text.Unload() }) // before the window closes
	hud.open()
	hud.settle()
	hud.SetColours(hudColoursOff) // every line in the text colour
	hud.run("mem 0 32")           // the command and four rows: five lines
	if n := len(hud.cur.scroll); n != 5 {
		t.Fatalf("the transcript has %d lines, want 5", n)
	}

	// the first and the last row of the screen with text in the transcript's part of the panel:
	// under the buttons, above the input line
	textH := hud.renderer.LineHeight(2)
	top := hud.panelTopY(h) + hudPad + 16*hudBtnScale + hudPad
	bottom := h - textH - hudPad/2
	span := func() (first, last int) {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		hud.Draw(w, h)
		rl.DrawRenderBatchActive()
		img := rl.LoadImageFromScreen()
		rl.EndDrawing()
		cols := rl.LoadImageColors(img)
		rl.UnloadImage(img)
		text := hud.theme.Text
		first, last = -1, -1
		for y := top; y < bottom; y++ {
			for x := 0; x < w; x++ {
				if c := cols[y*w+x]; c.R == text.R && c.G == text.G && c.B == text.B {
					if first < 0 {
						first = y
					}
					last = y
					break
				}
			}
		}
		return first, last
	}

	hud.SetLineGap(0)
	first0, last0 := span()
	if first0 < 0 || last0 <= first0 {
		t.Fatalf("no transcript was found in the panel (rows %d to %d)", first0, last0)
	}
	for _, gap := range []int{1, 5, 10} {
		hud.SetLineGap(gap)
		first, last := span()
		if first != first0 {
			t.Errorf("with %d pixels added the first line moved from row %d to %d", gap, first0, first)
		}
		if got, want := last-last0, 4*gap; got != want {
			t.Errorf("with %d pixels added the last of five lines is %d rows lower, want %d", gap, got, want)
		}
	}
}

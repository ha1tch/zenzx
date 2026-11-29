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

// TestGLWatchesWindowIsDrawn opens a window and draws the debugger's Watches window in it, with
// the real glyph renderer: hidden, it leaves the ground as it was; shown, with variables in two
// groups, its frame is the panel's colour with its heading's, its names' and its values' colours
// in it, and nothing of it is outside its frame; folded groups make it shorter; made small it is
// only its title; and with the menu of a type open, the menu is drawn over it.
//
// Dormant guard G-38 (docs/KNOWN_ISSUES.md): it opens a window.
//
//	DISPLAY=:99 LIBGL_ALWAYS_SOFTWARE=1 ZENZX_GL_TESTS=1 go test -run TestGLWatchesWindow -v .
func TestGLWatchesWindowIsDrawn(t *testing.T) {
	if os.Getenv("ZENZX_GL_TESTS") == "" {
		t.Skip("ZENZX_GL_TESTS is not set: this test opens a window (dormant guard G-38)")
	}
	runtime.LockOSThread() // not unlocked: the window's cleanup below runs after this function
	rl.SetTraceLogLevel(rl.LogNone)
	rl.InitWindow(1000, 700, "ZenZX watches")
	t.Cleanup(rl.CloseWindow)
	w, h := int(rl.GetScreenWidth()), int(rl.GetScreenHeight())

	_, zx := newTestBar(t, nil, "")
	hud, err := newDebugHUD(zx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { hud.text.Unload() }) // before the window closes
	zx.Debug().WriteMem(0x9000, []byte{0x34, 0x12, 0x78, 0x56, 0x03})
	zx.Debug().WriteMem(0x9020, []byte("ZENZX\x00"))

	ground := zenui.Colour{R: 200, G: 120, B: 40, A: 0xff}
	shot := func() []zenui.Colour {
		rl.BeginDrawing()
		rl.ClearBackground(rl.NewColor(ground.R, ground.G, ground.B, ground.A))
		hud.DrawWatches(w, h)
		rl.DrawRenderBatchActive()
		img := rl.LoadImageFromScreen()
		rl.EndDrawing()
		cols := rl.LoadImageColors(img)
		rl.UnloadImage(img)
		out := make([]zenui.Colour, len(cols))
		for i, c := range cols {
			out[i] = zenui.Colour{R: c.R, G: c.G, B: c.B, A: 0xff}
		}
		return out
	}
	count := func(p []zenui.Colour, in zenui.Rect, c zenui.Colour) int {
		n := 0
		for y := max(in.Y, 0); y < min(in.Y+in.H, h); y++ {
			for x := max(in.X, 0); x < min(in.X+in.W, w); x++ {
				if p[y*w+x] == c {
					n++
				}
			}
		}
		return n
	}
	whole := zenui.Rect{W: w, H: h}

	// hidden
	if p := shot(); count(p, whole, ground) != w*h {
		t.Fatal("the hidden window drew something")
	}

	hud.run("view 0x9000 u16 hex as score")
	hud.run("view 0x9004 as lives")
	hud.run("view 0x9020 asciiz as title in Game text")
	th := hud.theme
	p := shot()
	f := hud.watches.frame
	if f.W < 100 || f.H < 60 || f.X < w/2 {
		t.Fatalf("the window's frame is %+v", f)
	}
	for name, c := range map[string]zenui.Colour{"the panel's": th.Panel, "the headings'": th.DirText, "the names'": th.DimText, "the values'": th.Text, "the title bar's": th.Button} {
		if count(p, f, c) == 0 {
			t.Errorf("the window has none of %s colour %v", name, c)
		}
	}
	// outside the frame and its shadow, the ground is untouched
	outside := w*h - (f.W+3)*(f.H+3)
	if got := count(p, whole, ground); got < outside {
		t.Errorf("%d pixels of the ground are left, want at least %d: the window drew outside its frame", got, outside)
	}

	// folded, it is shorter
	tall := f.H
	for _, g := range hud.cur.e.ViewGroups() {
		g.Collapsed = true
	}
	shot()
	if hud.watches.frame.H >= tall {
		t.Errorf("with its groups folded the window is %d high, was %d", hud.watches.frame.H, tall)
	}
	for _, g := range hud.cur.e.ViewGroups() {
		g.Collapsed = false
	}

	// small: only the title
	hud.watches.minimised = true
	p = shot()
	if f := hud.watches.frame; f.H != hud.watches.title.H || count(p, f, th.Text) != 0 {
		t.Errorf("made small, the window is %d high (title %d) and still shows values", f.H, hud.watches.title.H)
	}
	hud.watches.minimised = false

	// the menu of a type, drawn over the window and beyond it
	shot()
	row := watchRowOf(t, hud, "", "score")
	x, y := centreOf(row.typeRect)
	hud.UpdateWatches(zenui.Input{MouseX: x, MouseY: y, MousePressed: true, MouseDown: true}, w, h)
	if hud.watches.menu == nil {
		t.Fatal("a press on the type did not open the menu")
	}
	before := count(shot(), whole, ground)
	hud.watches.menu = nil
	after := count(shot(), whole, ground)
	if before >= after {
		t.Errorf("with the menu open %d pixels of the ground show, without it %d: the menu was not drawn", before, after)
	}
}

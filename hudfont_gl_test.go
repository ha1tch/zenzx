//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"os"
	"runtime"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/ha1tch/zenzx/pkg/fonts"
)

// TestGLDebuggerFontFollowsTheChosenFont opens a window and, for each face the program has, tells
// the debugger that the program is in it, as the host does every frame. The debugger's text is
// then measured through the real glyph renderer: the cell of that face when it is monospaced, and
// of Sinclair Narrow when it is not (Tom Thumb). Then the debugger is drawn, open, with a
// transcript in it, and the panel is checked for ink.
//
// Dormant guard G-36 (docs/KNOWN_ISSUES.md): it opens a window.
//
//	DISPLAY=:99 LIBGL_ALWAYS_SOFTWARE=1 ZENZX_GL_TESTS=1 go test -run TestGLDebuggerFont -v .
func TestGLDebuggerFontFollowsTheChosenFont(t *testing.T) {
	if os.Getenv("ZENZX_GL_TESTS") == "" {
		t.Skip("ZENZX_GL_TESTS is not set: this test opens a window (dormant guard G-36)")
	}
	runtime.LockOSThread() // not unlocked: the window's cleanup below runs after this function
	rl.SetTraceLogLevel(rl.LogNone)
	rl.InitWindow(1000, 700, "ZenZX debugger font")
	t.Cleanup(rl.CloseWindow)
	w, h := int(rl.GetScreenWidth()), int(rl.GetScreenHeight())

	_, zx := newTestBar(t, nil, "")
	hud, err := newDebugHUD(zx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { hud.text.Unload() }) // before the window closes
	if hud.fontName != fonts.NameSinclairNarrow {
		t.Fatalf("a new debugger is in %s, not Sinclair Narrow", hud.fontName)
	}
	hud.open()
	hud.settle()
	for _, cmd := range []string{"regs", "dis 0 8", "mem 0 32"} {
		hud.input = []rune(cmd)
		hud.submit()
	}

	cell := func(name fonts.Name) (int, int) {
		f, err := fonts.Load(name)
		if err != nil {
			t.Fatal(err)
		}
		return f.CellWidth, f.CellHeight
	}
	for _, name := range fonts.All {
		hud.SetFont(name)
		want := name
		if !fonts.Monospaced(name) {
			want = fonts.NameSinclairNarrow
		}
		if hud.fontName != want {
			t.Errorf("%s chosen: the debugger is in %s, want %s", name, hud.fontName, want)
		}
		wantW, wantH := cell(want)
		if got := hud.renderer.TextWidth("0", 1); got != wantW {
			t.Errorf("%s chosen: the debugger's characters are %d wide, want %d (%s)", name, got, wantW, want)
		}
		if got := hud.renderer.LineHeight(1); got < wantH {
			t.Errorf("%s chosen: the debugger's lines are %d high, want at least %d (%s)", name, got, wantH, want)
		}
		// columns: two lines of as many characters are as wide as each other
		if a, b := hud.renderer.TextWidth("0000  F3 AF", 2), hud.renderer.TextWidth("WWWW  il.,'", 2); a != b {
			t.Errorf("%s chosen: two lines of eleven characters are %d and %d wide in %s", name, a, b, want)
		}
		text := hud.text
		hud.SetFont(name) // the same font again: nothing is loaded
		if hud.text != text {
			t.Errorf("%s chosen twice: the face was loaded again", name)
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		hud.Draw(w, h)
		rl.DrawRenderBatchActive()
		img := rl.LoadImageFromScreen()
		rl.EndDrawing()
		cols := rl.LoadImageColors(img)
		rl.UnloadImage(img)
		top := hud.panelTopY(h)
		distinct := map[[3]uint8]bool{}
		for y := top + 2; y < h-2; y++ {
			for x := 2; x < w-2; x++ {
				c := cols[y*w+x]
				distinct[[3]uint8{c.R, c.G, c.B}] = true
			}
		}
		if len(distinct) < 3 {
			t.Errorf("%s chosen: the debugger drew %d colours: nothing is in it", name, len(distinct))
		}
	}
}

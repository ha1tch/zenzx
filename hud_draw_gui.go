//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"time"

	"github.com/ha1tch/zenui"
)

// Transport-button sprites, in the dock icon's own ink/mask-hex notation
// (dockicon_gui.go): one string a row, four hex digits of ink, a slash, four
// of mask; bit 15 is the leftmost pixel. Monochromatic, drawn as horizontal
// runs by the same parseIcon/iconRuns the dock tile uses.
var transportSprites = map[string][16]string{
	"play": {
		"0000/0000", "0000/0000", "0600/0600", "0700/0700", "0780/0780", "07c0/07c0",
		"07e0/07e0", "07f0/07f0", "07f0/07f0", "07e0/07e0", "07c0/07c0", "0780/0780",
		"0700/0700", "0600/0600", "0000/0000", "0000/0000",
	},
	// rewind is two triangles pointing left, for the tape deck (tapedeck_gui.go); the
	// debugger's row (hudButtons, hud_gui.go) has no rewind.
	"rewind": {
		"0000/0000", "0000/0000", "0204/0204", "060c/060c", "0e1c/0e1c", "1e3c/1e3c",
		"3e7c/3e7c", "7efc/7efc", "7efc/7efc", "3e7c/3e7c", "1e3c/1e3c", "0e1c/0e1c",
		"060c/060c", "0204/0204", "0000/0000", "0000/0000",
	},
	// recycle is two arrows chasing each other round a ring, for the Machine menu's Reset row.
	"recycle": {
		"0000/0000", "0000/0000", "07f8/07f8", "1c3c/1c3c", "183c/183c", "3030/3030",
		"2000/2000", "0000/0000", "0000/0000", "0004/0004", "0c0c/0c0c", "3c18/3c18",
		"3c38/3c38", "1fe0/1fe0", "0000/0000", "0000/0000",
	},
	"pause": {
		"0000/0000", "0000/0000", "0e38/0e38", "0e38/0e38", "0e38/0e38", "0e38/0e38",
		"0e38/0e38", "0e38/0e38", "0e38/0e38", "0e38/0e38", "0e38/0e38", "0e38/0e38",
		"0e38/0e38", "0e38/0e38", "0000/0000", "0000/0000",
	},
	"step": {
		"0000/0000", "0000/0000", "1818/1818", "1c18/1c18", "1e18/1e18", "1f18/1f18",
		"1f98/1f98", "1fd8/1fd8", "1fd8/1fd8", "1f98/1f98", "1f18/1f18", "1e18/1e18",
		"1c18/1c18", "1818/1818", "0000/0000", "0000/0000",
	},
	"run": {
		"0000/0000", "0000/0000", "1860/1860", "1c70/1c70", "1e78/1e78", "1f7c/1f7c",
		"1ffe/1ffe", "1fff/1fff", "1fff/1fff", "1ffe/1ffe", "1f7c/1f7c", "1e78/1e78",
		"1c70/1c70", "1860/1860", "0000/0000", "0000/0000",
	},
	"stop": {
		"0000/0000", "0000/0000", "0ff0/0ff0", "0ff0/0ff0", "0ff0/0ff0", "0ff0/0ff0",
		"0ff0/0ff0", "0ff0/0ff0", "0ff0/0ff0", "0ff0/0ff0", "0ff0/0ff0", "0ff0/0ff0",
		"0ff0/0ff0", "0000/0000", "0000/0000", "0000/0000",
	},
}

// parseTransportSprites parses every transport sprite once, reusing
// dockicon_gui.go's parseIcon. A sprite that fails to parse is simply absent
// (drawn as a labelled gap); none should, since they are literals here.
func parseTransportSprites() map[string][16]iconRow {
	out := make(map[string][16]iconRow, len(transportSprites))
	for name, rows := range transportSprites {
		if icon, err := parseIcon(rows); err == nil {
			out[name] = icon
		}
	}
	return out
}

// drawSprite draws one transport sprite at (x,y) with integer scale s in the
// given ink colour, reusing dockicon_gui.go's iconRuns. Only ink pixels are
// drawn; paper is left transparent so the panel shows through (the dock
// icon's own convention for an on-panel glyph).
func (h *debugHUD) drawSprite(icon [16]iconRow, x, y, s int, ink zenui.Colour) {
	x0, y0, x1, y1 := iconBounds(icon)
	_ = x1
	_ = y1
	for _, run := range iconRuns(icon) {
		if !run.ink {
			continue
		}
		h.renderer.FillRect(zenui.Rect{
			X: x + (run.x-x0)*s,
			Y: y + (run.y-y0)*s,
			W: run.n * s,
			H: s,
		}, ink)
	}
}

// Draw renders the HUD over the current frame: a dim backdrop, a panel with
// the transport button row, the scrollback pane and the input line. screenW
// and screenH are the current framebuffer size in device pixels. The buttons
// are where buttonRects says, which is also where UpdatePointer looks for the
// pointer; the transcript's lines are coloured by drawLine.
func (h *debugHUD) Draw(screenW, screenH int) {
	if !h.Visible() {
		return
	}
	th := h.theme
	anim := h.anim // 0 hidden .. 1 shown

	// The dim over the running screen fades in with the slide.
	h.renderer.FillRect(zenui.Rect{X: 0, Y: 0, W: screenW, H: screenH}, zenui.Colour{R: 0, G: 0, B: 0, A: uint8(90 * anim)})

	// Panel across the bottom, its height the draggable fraction, slid down by
	// (1-anim) of its own height so it eases up from the bottom edge on open and
	// back down on close.
	panelH := int(float32(screenH) * h.heightFrac)
	slide := int(float32(panelH) * (1 - anim))
	panelY := screenH - panelH + slide
	h.renderer.FillRect(zenui.Rect{X: 0, Y: panelY, W: screenW, H: panelH}, th.Panel)

	// Resize gripper on the top edge: a short horizontal handle that, as it
	// appears, grows from the centre out to its full width while it fades in --
	// gripGlow drives width, colour and alpha together, so showing it eases
	// open from the middle and hiding it eases back to a point. It brightens
	// from the border colour toward the accent as it appears.
	if h.gripGlow > 0 {
		g := easeInOutCubic(h.gripGlow) // ease the grow/fade, not linear

		// A thin 1px accent line along the panel's top edge, growing from the
		// centre to the full width as it fades in -- the same animation as the
		// gripper, a full-width underline beneath the handle.
		lineW := int(float32(screenW) * g) // 0 -> full screen width, centred
		if lineW > 0 {
			lineCol := zenui.Colour{R: th.DirText.R, G: th.DirText.G, B: th.DirText.B, A: uint8(255 * g)}
			h.renderer.FillRect(zenui.Rect{X: (screenW - lineW) / 2, Y: panelY, W: lineW, H: 1}, lineCol)
		}

		// The gripper handle: a short bar that grows from the centre out to its
		// full width while it fades in. gripGlow drives width, colour and alpha
		// together, so showing eases open from the middle and hiding eases back
		// to a point. It brightens from the border colour toward the accent.
		fullW := screenW / 6
		gw := int(float32(fullW) * g) // grows from 0 at the centre
		gh := 4
		gx := (screenW - gw) / 2 // stays centred as it widens
		gy := panelY - gh/2
		col := zenui.Colour{
			R: uint8(float32(th.Border.R) + (float32(th.DirText.R)-float32(th.Border.R))*g),
			G: uint8(float32(th.Border.G) + (float32(th.DirText.G)-float32(th.Border.G))*g),
			B: uint8(float32(th.Border.B) + (float32(th.DirText.B)-float32(th.Border.B))*g),
			A: uint8(255 * g),
		}
		if gw > 0 {
			h.renderer.FillRect(zenui.Rect{X: gx, Y: gy, W: gw, H: gh}, col)
		}
	}

	pad := hudPad
	scale := 2 // text scale
	// textH is a line of text, and lineH what the transcript advances by from one line to the
	// next: the text and the room the Line spacing setting adds.
	textH := h.renderer.LineHeight(scale)
	lineH := textH + h.lineGap

	// The row of buttons along the panel top (hudButtons): each a face with its picture, the
	// face lighter under the pointer.
	btnPx := 16 * hudBtnScale
	btnGap := hudBtnGap
	bx := pad
	by := panelY + pad
	for i, face := range h.buttonRects(screenH) {
		b := hudButtons[i]
		col := th.Button
		if h.hotButton == b.sprite {
			col = th.ButtonHot
		}
		h.renderer.FillRect(face, col)
		if icon, ok := h.sprites[b.sprite]; ok {
			// the picture's own box (drawSprite draws from its corner), in the middle of the face
			x0, y0, x1, y1 := iconBounds(icon)
			ix := face.X + (face.W-(x1-x0)*hudBtnScale)/2
			iy := face.Y + (face.H-(y1-y0)*hudBtnScale)/2
			h.drawSprite(icon, ix, iy, hudBtnScale, th.ButtonText)
		}
		bx = face.X + face.W - hudBtnInset + btnGap
	}

	// Caption + status to the right of the buttons: which machine is being
	// debugged, then its run state. The caption matters in -multi, where the
	// HUD follows whichever machine is in front.
	state := "running"
	if h.active {
		state = "stopped"
	}
	// While the pointer is over a button, the status says what the button does.
	for _, b := range hudButtons {
		if h.hotButton == b.sprite {
			state = b.label
		}
	}
	cap := h.caption
	if cap == "" {
		cap = "machine"
	}
	// The caption is drawn in the theme's DirText accent (the warm highlight
	// used for directory entries) -- a mild contrast against the panel that
	// marks "which machine this is" without the strong blue of SelFill. The
	// Sinclair BDF face has no '[' ']' glyphs, so the caption carries no
	// brackets.
	statusY := by + (btnPx-textH)/2
	capText := " " + cap + "  "
	capW := h.renderer.TextWidth(capText, scale)
	h.renderer.DrawText(capText, bx+btnGap, statusY, scale, th.DirText)
	h.renderer.DrawText(state, bx+btnGap+capW, statusY, scale, th.DimText)

	// Scrollback pane below the buttons.
	textTop := by + btnPx + pad
	avail := (panelY + panelH) - textTop - textH - pad
	maxLines := avail / lineH
	if maxLines > hudVisibleLines {
		maxLines = hudVisibleLines
	}
	start := 0
	if len(h.cur.scroll) > maxLines {
		start = len(h.cur.scroll) - maxLines
	}
	y := textTop
	for _, ln := range h.cur.scroll[start:] {
		h.drawLine(ln, pad, y, scale, th.Text)
		y += lineH
	}

	// Input line at the panel bottom, with a blinking caret.
	inputY := panelY + panelH - textH - pad/2
	caret := ""
	if time.Now().UnixMilli()/500%2 == 0 { // ~1Hz blink
		caret = "_"
	}
	h.renderer.DrawText("> "+string(h.input)+caret, pad, inputY, scale, th.Text)
}

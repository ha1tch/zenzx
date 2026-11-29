//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"testing"
	"time"

	"github.com/ha1tch/zenui"

	"github.com/ha1tch/zenzx/pkg/fonts"
)

// openTestHUD is a HUD as it stands once it has been opened and its slide has ended: it owns the
// keyboard and its panel is fully shown. It has no window and no machine, which the commands these
// tests type do not need.
func openTestHUD() *debugHUD {
	return &debugHUD{
		active:     true,
		opening:    true,
		anim:       1,
		animStart:  time.Now().Add(-2 * menuBarSlideTime),
		cur:        &hudSession{},
		heightFrac: hudDefaultFrac,
	}
}

// settle moves the HUD's clock past the end of whichever slide is under way.
func (h *debugHUD) settle() {
	h.animStart = time.Now().Add(-2 * menuBarSlideTime)
	h.UpdateAnim()
}

// Typing quit closes the debugger as Alt+D does: the keyboard goes back to the machine at once and
// the panel slides away. It used to give the keyboard back and leave the panel on the screen, with
// nothing left that would take it away.
func TestHUDQuitClosesThePanel(t *testing.T) {
	for _, word := range []string{"quit", "q"} {
		h, _ := machineHUD(t)
		h.HandleInput(zenui.Input{Chars: []rune(word)})
		h.HandleInput(zenui.Input{Keys: []zenui.Key{zenui.KeyEnter}})
		if h.Active() {
			t.Fatalf("%s: the debugger still owns the keyboard", word)
		}
		if !h.Visible() {
			t.Errorf("%s: the panel went at once, with no slide", word)
		}
		h.settle()
		if h.Visible() {
			t.Errorf("%s: the panel is still on the screen after the slide's time (anim %v)", word, h.anim)
		}
	}
}

// Closed by quit, the debugger opens again as from any other close, and closes again.
func TestHUDOpensAndClosesAgainAfterQuit(t *testing.T) {
	h, _ := machineHUD(t)
	h.HandleInput(zenui.Input{Chars: []rune("quit")})
	h.HandleInput(zenui.Input{Keys: []zenui.Key{zenui.KeyEnter}})
	h.settle()

	h.Toggle()
	if !h.Active() || !h.Visible() {
		t.Fatal("the debugger did not open again")
	}
	h.settle()
	if h.anim != 1 {
		t.Errorf("opened again, the panel stopped at %v, not fully shown", h.anim)
	}
	h.Toggle()
	h.settle()
	if h.Active() || h.Visible() {
		t.Errorf("the debugger did not close again (active %v, anim %v)", h.Active(), h.anim)
	}
}

// The debugger's text is in the program's font when that is a monospaced one, and in Sinclair
// Narrow when it is not.
func TestHUDFontIsTheChosenOneWhenMonospaced(t *testing.T) {
	sawProportional := false
	for _, name := range fonts.All {
		got := hudFontFor(name)
		if fonts.Monospaced(name) {
			if got != name {
				t.Errorf("%s is monospaced, and the debugger would use %s", name, got)
			}
			continue
		}
		sawProportional = true
		if got != fonts.NameSinclairNarrow {
			t.Errorf("%s is not monospaced, and the debugger would use %s, not Sinclair Narrow", name, got)
		}
	}
	if !sawProportional {
		t.Error("no bundled face is proportional: the fallback was not tested")
	}
	if got := hudFontFor(fonts.Name("no such face")); got != fonts.NameSinclairNarrow {
		t.Errorf("an unknown face gives %s, not Sinclair Narrow", got)
	}
}

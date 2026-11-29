//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"strings"
	"testing"

	"github.com/ha1tch/zenui"

	"github.com/ha1tch/zenzx/pkg/debug"
	"github.com/ha1tch/zenzx/pkg/settingsconfig"
)

// prefRowAt finds a row of the Preferences window by its tab and its label.
func prefRowAt(t *testing.T, w *prefsWindow, tab, label string) (si, ri int) {
	t.Helper()
	for s, sec := range w.sections {
		for i, row := range sec.rows {
			if sec.tab == tab && row.label == label {
				return s, i
			}
		}
	}
	t.Fatalf("Preferences has no row %q on the %s tab", label, tab)
	return 0, 0
}

// The debugger has a tab of its own in Preferences: its colours as a choice, and the room
// between its lines and its run budget as numbers with buttons to step them. The numbers start
// at what the program holds, a press on a button steps the number and saves, and the buttons stop
// at the ends of the range.
func TestPreferencesDebuggerTabStepsItsNumbers(t *testing.T) {
	b, zx := newTestBar(t, nil, "")
	saved := 0
	w := newPrefsWindow(b.prefSections(zx), "/some/where/settings.json", func() { saved++ })
	r := testNoopRenderer{}
	const screenW, screenH = 1000, 800
	w.layout(r, screenW, screenH)
	if w.tabIndex("Debugger") != len(w.tabNames)-1 {
		t.Fatalf("the tabs are %q: Debugger is not the last", w.tabNames)
	}
	w.tabs.Selected = w.tabIndex("Debugger")
	textW := func(s string) int { return r.TextWidth(s, w.scale) }

	if si, ri := prefRowAt(t, w, "Debugger", "Colours"); w.radios[si][ri] == nil || len(w.radios[si][ri].Options) != len(hudColoursWords) {
		t.Error("Colours is not a choice among the flavours and off")
	}

	press := func(label, button string) {
		t.Helper()
		si, ri := prefRowAt(t, w, "Debugger", label)
		st := w.steppers[si][ri]
		if st == nil {
			t.Fatalf("%s is not a stepper", label)
		}
		w.layout(r, screenW, screenH)
		rect, ok := st.ButtonRect(button, w.areas[si][ri], w.lineH, textW)
		if !ok {
			t.Fatalf("%s has no %q button", label, button)
		}
		in := zenui.Input{MouseX: rect.X + rect.W/2, MouseY: rect.Y + rect.H/2, MouseDown: true, MousePressed: true}
		if res := w.Update(in, r, screenW, screenH); res != prefsOpen {
			t.Fatalf("a press on %s closed the window", label)
		}
	}

	// Line spacing: 0 to 10, by one.
	if b.hudLineGap != 0 {
		t.Fatalf("the line spacing starts at %d", b.hudLineGap)
	}
	si, ri := prefRowAt(t, w, "Debugger", "Line spacing")
	if st := w.steppers[si][ri]; st.Min != 0 || st.Max != 10 || st.Big != 0 {
		t.Errorf("Line spacing steps from %d to %d (big %d), want 0 to 10 by one", st.Min, st.Max, st.Big)
	}
	press("Line spacing", "<") // already at the least: nothing
	if b.hudLineGap != 0 || saved != 0 {
		t.Errorf("stepping down from 0 gave %d, saved %d times", b.hudLineGap, saved)
	}
	press("Line spacing", ">")
	press("Line spacing", ">")
	press("Line spacing", ">")
	if b.hudLineGap != 3 || saved != 3 {
		t.Errorf("three steps up gave %d, saved %d times", b.hudLineGap, saved)
	}
	press("Line spacing", "<")
	if b.hudLineGap != 2 {
		t.Errorf("a step down gave %d", b.hudLineGap)
	}
	for i := 0; i < 20; i++ {
		press("Line spacing", ">")
	}
	if b.hudLineGap != 10 {
		t.Errorf("stepping up without end gave %d, want 10", b.hudLineGap)
	}
	w.layout(r, screenW, screenH)
	if got := w.steppers[si][ri].Value; got != 10 {
		t.Errorf("the stepper shows %d", got)
	}
	if got := w.steppers[si][ri].Format(10); got != "10 px" {
		t.Errorf("the number is written %q", got)
	}

	// Run budget: 1 to 100 million, by one and by ten, 20 to begin with.
	if b.hudRunBudget != settingsconfig.DefaultDebugBudget || settingsconfig.DefaultDebugBudget*1_000_000 != debug.DefaultRunBudget {
		t.Fatalf("the run budget starts at %d million; the engine's own is %d", b.hudRunBudget, debug.DefaultRunBudget)
	}
	press("Run budget", ">>")
	press("Run budget", ">")
	if b.hudRunBudget != 31 {
		t.Errorf("ten and one up from 20 gave %d", b.hudRunBudget)
	}
	for i := 0; i < 12; i++ {
		press("Run budget", "<<")
	}
	if b.hudRunBudget != 1 {
		t.Errorf("stepping down without end gave %d, want 1", b.hudRunBudget)
	}
	for i := 0; i < 12; i++ {
		press("Run budget", ">>")
	}
	if b.hudRunBudget != 100 {
		t.Errorf("stepping up without end gave %d, want 100", b.hudRunBudget)
	}

	// Both are kept: what is saved has them, and a bar made from that starts with them.
	s := b.currentSettings(zx)
	if s.DebugLineGap != 10 || s.DebugBudget != 100 {
		t.Errorf("saved: line gap %d, budget %d", s.DebugLineGap, s.DebugBudget)
	}
	b2, _ := newTestBar(t, s, "")
	if b2.hudLineGap != 10 || b2.hudRunBudget != 100 {
		t.Errorf("read back: line gap %d, budget %d", b2.hudLineGap, b2.hudRunBudget)
	}

	// The rows have help text, which the label and the buttons answer for.
	for _, label := range []string{"Line spacing", "Run budget"} {
		si, ri := prefRowAt(t, w, "Debugger", label)
		w.layout(r, screenW, screenH)
		l := w.labels[si][ri]
		if key, text, _ := w.tipTarget(l.X+2, l.Y+l.H/2, textW); key == "" || text == "" {
			t.Errorf("%s: the label has no help text", label)
		}
		rect, _ := w.steppers[si][ri].ButtonRect(">", w.areas[si][ri], w.lineH, textW)
		if key, _, _ := w.tipTarget(rect.X+1, rect.Y+1, textW); key == "" {
			t.Errorf("%s: its buttons have no help text", label)
		}
	}
}

// The window still fits with the Debugger tab in it, and every row of that tab is inside it.
func TestPreferencesDebuggerTabFits(t *testing.T) {
	b, zx := newTestBar(t, nil, "")
	w := newPrefsWindow(b.prefSections(zx), "", func() {})
	r := testNoopRenderer{}
	for _, size := range [][2]int{{1000, 800}, {640, 480}} {
		w.layout(r, size[0], size[1])
		for si, sec := range w.sections {
			if sec.tab != "Debugger" {
				continue
			}
			for ri, row := range sec.rows {
				a, l := w.areas[si][ri], w.labels[si][ri]
				if a.Y < w.panel.Y || a.Y+a.H > w.barArea.Y || l.W <= 0 || a.X < l.X+l.W {
					t.Errorf("%dx%d: %q: control %+v, label %+v, panel %+v", size[0], size[1], row.label, a, l, w.panel)
				}
				if ri > 0 && a.Y < w.areas[si][ri-1].Y+w.areas[si][ri-1].H {
					t.Errorf("%dx%d: %q overlaps the row above it", size[0], size[1], row.label)
				}
			}
		}
	}
}

// The line spacing the HUD is told is kept within the setting's range.
func TestHUDLineGapIsKeptInRange(t *testing.T) {
	h := openTestHUD()
	for _, c := range [][2]int{{0, 0}, {4, 4}, {10, 10}, {11, 10}, {99, 10}, {-3, 0}} {
		h.SetLineGap(c[0])
		if h.lineGap != c[1] {
			t.Errorf("told %d, the HUD keeps %d, want %d", c[0], h.lineGap, c[1])
		}
	}
}

// The run budget the HUD is told is what a run stops at when nothing else stops it, for the
// machine it has and for one it is attached to later.
func TestHUDRunBudgetIsTheEnginesBudget(t *testing.T) {
	h, _ := machineHUD(t)
	lastStop := func() string {
		t.Helper()
		for i := len(h.cur.scroll) - 1; i >= 0; i-- {
			if strings.Contains(h.cur.scroll[i], "stopped:") {
				return h.cur.scroll[i]
			}
		}
		t.Fatalf("no stop in %q", h.cur.scroll)
		return ""
	}
	h.SetRunBudget(1)
	h.run("run") // the test machine's memory is empty: nothing stops it but the budget
	if s := lastStop(); !strings.Contains(s, "budget") || !strings.Contains(s, "1000000 ") {
		t.Errorf("with a budget of 1 million, run says %q", s)
	}
	h.SetRunBudget(2)
	h.run("run")
	if s := lastStop(); !strings.Contains(s, "2000000 ") {
		t.Errorf("with a budget of 2 million, run says %q", s)
	}
	// another machine, attached afterwards
	_, other := newTestBar(t, nil, "")
	h.AttachMachine(other, "")
	h.run("run")
	if s := lastStop(); !strings.Contains(s, "2000000 ") {
		t.Errorf("a machine attached later runs to %q", s)
	}
	// out of range
	h.SetRunBudget(0)
	if h.runBudget != 1_000_000 {
		t.Errorf("told 0, the budget is %d", h.runBudget)
	}
	h.SetRunBudget(5000)
	if h.runBudget != settingsconfig.MaxDebugBudget*1_000_000 {
		t.Errorf("told 5000, the budget is %d", h.runBudget)
	}
}

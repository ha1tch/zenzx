//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ha1tch/zenui"

	"github.com/ha1tch/zenzx/pkg/debug"
)

// carry takes the Watches window by its title and lets it go where its corner would be at
// (x, y) if nothing held it back.
func carry(h *debugHUD, r *paintRenderer, x, y int) {
	w := &h.watches
	watchFrame(h, r, zenui.Input{})
	gx, gy := w.title.X+w.title.W/2-40, w.title.Y+w.title.H/2
	dx, dy := gx-w.frame.X, gy-w.frame.Y
	watchFrame(h, r, zenui.Input{MouseX: gx, MouseY: gy, MousePressed: true, MouseDown: true})
	watchFrame(h, r, zenui.Input{MouseX: x + dx, MouseY: y + dy, MouseDown: true})
	watchFrame(h, r, zenui.Input{MouseX: x + dx, MouseY: y + dy})
	watchFrame(h, r, zenui.Input{})
}

// Carried near a border of the window, the Watches window is taken to it, from either side;
// away from the borders it stays where it is put; and carried on past a border it hangs over
// it, as far as leaves a piece of its title inside that can be taken hold of.
func TestWatchesWindowSnapsToBordersAndMayHangOverThem(t *testing.T) {
	h, _, r := watchesOn(t)
	h.run("view 0x9000 as score")
	w := &h.watches
	watchFrame(h, r, zenui.Input{})
	width, height := w.frame.W, w.frame.H

	for _, c := range []struct {
		name         string
		x, y         int
		wantX, wantY int
	}{
		{"in the middle", 300, 250, 300, 250},
		{"near the left", 9, 250, 0, 250},
		{"just over the left", -8, 250, 0, 250},
		{"near the top", 300, 7, 300, 0},
		{"near the right", watchW - width - 10, 250, watchW - width, 250},
		{"just over the right", watchW - width + 6, 250, watchW - width, 250},
		{"near the bottom", 300, watchH - height - 11, 300, watchH - height},
		{"just over the bottom", 300, watchH - height + 5, 300, watchH - height},
		{"in a corner", 5, 4, 0, 0},
		{"past the snap, over the left", -60, 250, -60, 250},
		{"past the snap, over the right", watchW - width + 80, 250, watchW - width + 80, 250},
		{"past the snap, over the bottom", 300, watchH - height + 30, 300, watchH - height + 30},
		{"not quite near", 20, 250, 20, 250},
	} {
		carry(h, r, 300, 250) // from the middle each time
		carry(h, r, c.x, c.y)
		if w.frame.X != c.wantX || w.frame.Y != c.wantY {
			t.Errorf("%s: carried to (%d,%d), the window is at (%d,%d), want (%d,%d)", c.name, c.x, c.y, w.frame.X, w.frame.Y, c.wantX, c.wantY)
		}
	}

	// As far over the right as it goes: the beginning of its title is left inside.
	carry(h, r, 300, 250)
	carry(h, r, 5000, 250)
	if w.frame.X != watchW-watchGrab {
		t.Errorf("carried far to the right, the window is at %d, want %d", w.frame.X, watchW-watchGrab)
	}
	if !watchFrame(h, r, zenui.Input{MouseX: watchW - watchGrab/2, MouseY: w.title.Y + w.title.H/2}) {
		t.Error("what is left of the title at the right does not take the pointer")
	}
	// As far over the left: its buttons and a piece of title before them.
	carry(h, r, 300, 250)
	carry(h, r, -5000, 250)
	if w.frame.X >= 0 || w.minBtn.X != watchGrab || w.closeBtn.X+w.closeBtn.W > watchW {
		t.Errorf("carried far to the left, the window is at %d with its buttons from %d", w.frame.X, w.minBtn.X)
	}
	// Up, it cannot go over the top, where its title is; down, the title stays whole.
	carry(h, r, 300, 250)
	carry(h, r, 300, -5000)
	if w.frame.Y != 0 {
		t.Errorf("carried far up, the window is at %d", w.frame.Y)
	}
	carry(h, r, 300, 250)
	carry(h, r, 300, 5000)
	if w.frame.Y != watchH-w.title.H {
		t.Errorf("carried far down, the window is at %d, want its title on the bottom edge at %d", w.frame.Y, watchH-w.title.H)
	}
	// A smaller window: what hung over the old one's edge is brought back to the new one's.
	carry(h, r, 300, 250)
	carry(h, r, watchW+500, 250)
	h.watches.Draw(r, h.theme, h.cur.e, 600, 400)
	if w.frame.X != 600-watchGrab {
		t.Errorf("in a window made narrower, it is at %d, want %d", w.frame.X, 600-watchGrab)
	}
}

func snapCases() [][4]int {
	return [][4]int{{0, 100, 1000, 0}, {12, 100, 1000, 0}, {-12, 100, 1000, 0}, {13, 100, 1000, 13}, {-13, 100, 1000, -13},
		{900, 100, 1000, 900}, {888, 100, 1000, 900}, {912, 100, 1000, 900}, {913, 100, 1000, 913}, {500, 100, 1000, 500}}
}

func TestSnapEdge(t *testing.T) {
	for _, c := range snapCases() {
		if got := snapEdge(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("an edge at %d of a window %d wide in %d: %d, want %d", c[0], c[1], c[2], got, c[3])
		}
	}
}

// drewFill says whether the renderer was asked for a rectangle of a colour.
func drewFill(r *paintRenderer, c zenui.Colour) bool {
	for _, f := range r.fills {
		if f.colour == c {
			return true
		}
	}
	return false
}

// A stop condition is shown in the Watches window: its variable is marked and the condition is
// written under it. When it comes true while the machine runs by itself, the debugger is told,
// the transcript says what stopped, and the variable is picked out until the machine runs again.
func TestStopConditionIsShownAndStopsARunningMachine(t *testing.T) {
	h, zx, r := watchesOn(t)
	h.run("view 0x9000 u16 as score")
	h.ToggleWatches() // away: the stop command brings it back
	h.run("stop score >= 5000")
	if !h.WatchesShown() {
		t.Fatal("putting a stop on a variable did not show the window")
	}
	watchFrame(h, r, zenui.Input{})
	if len(h.watches.rows) != 3 || !h.watches.rows[2].cond {
		t.Fatalf("the rows are %d, want a heading, the variable and its condition", len(h.watches.rows))
	}
	if !r.drew("stops when it >= 5000") || !drewFill(r, watchStopColour) || drewFill(r, h.theme.SelFill) {
		t.Errorf("the condition is not shown as armed: %q", r.texts)
	}
	// a click on the condition's row is not a click on a type
	x, y := centreOf(h.watches.rows[2].rect)
	watchFrame(h, r, zenui.Input{MouseX: h.watches.rows[2].rect.X + h.watches.rows[2].rect.W - 4, MouseY: y, MousePressed: true, MouseDown: true})
	if h.watches.menu != nil {
		t.Error("a click on the condition's row opened the type menu")
	}
	_ = x

	// the machine runs by itself: nothing yet
	if h.PollLiveStop() {
		t.Fatal("a stop was reported with the condition false")
	}
	zx.Debug().WriteMem(0x9000, []byte{0x88, 0x13}) // 5000
	lines := len(h.cur.scroll)
	if !h.PollLiveStop() {
		t.Fatal("the condition came true and no stop was reported")
	}
	said := strings.Join(h.cur.scroll[lines:], "\n")
	if !strings.Contains(said, "stopped: score >= 5000, it is 5000 (while running)") || !strings.Contains(said, "PC=") {
		t.Errorf("the transcript says:\n%s", said)
	}
	if h.PollLiveStop() {
		t.Error("the same stop was reported again")
	}
	watchFrame(h, r, zenui.Input{})
	if !r.drew("stopped: it >= 5000") || r.drew("stops when it") || !drewFill(r, h.theme.SelFill) {
		t.Errorf("the variable that stopped the machine is not picked out: %q", r.texts)
	}
	// the debugger closes, the machine runs again: the mark goes, the condition stays
	h.Close()
	watchFrame(h, r, zenui.Input{})
	if !r.drew("stops when it >= 5000") || drewFill(r, h.theme.SelFill) {
		t.Errorf("after the machine ran again: %q", r.texts)
	}

	h.open()
	h.run("stop -score")
	watchFrame(h, r, zenui.Input{})
	if len(h.watches.rows) != 2 || drewFill(r, watchStopColour) || r.drew("stops when") {
		t.Errorf("with the stop removed there are %d rows, drawn %q", len(h.watches.rows), r.texts)
	}
}

// A run from the debugger stops at the instruction that makes a condition true, and says so.
func TestDebuggerRunStopsAtACondition(t *testing.T) {
	h, zx := machineHUD(t)
	// 8000 LD A,5 ; 8002 LD (0x9000),A ; 8005 JR 8005
	zx.Debug().WriteMem(0x8000, []byte{0x3E, 0x05, 0x32, 0x00, 0x90, 0x18, 0xFE})
	zx.Debug().SetPC(0x8000)
	h.run("stop 9000 as v == 5")
	lines := len(h.cur.scroll)
	h.run("run")
	said := strings.Join(h.cur.scroll[lines:], "\n")
	if !strings.Contains(said, "stopped: v == 5, it is 5 (by PC 8002)") {
		t.Errorf("the run said:\n%s", said)
	}
	if pc := zx.Debug().PC(); pc != 0x8005 {
		t.Errorf("the machine stopped at %04X, want just after the write", pc)
	}
	if _, v := h.cur.e.FindView("v"); !v.Hit {
		t.Error("the variable is not marked")
	}
}

// The type menu sets and clears the stop that needs no value, names the condition there is, and
// offers "No stop" only when there is one.
func TestWatchesMenuSetsAndClearsAStop(t *testing.T) {
	h, _, r := watchesOn(t)
	h.run("view 0x9000 as score")
	watchFrame(h, r, zenui.Input{})
	open := func() *zenui.Menu {
		t.Helper()
		row := watchRowOf(t, h, "", "score")
		x, y := centreOf(row.typeRect)
		watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y, MousePressed: true, MouseDown: true})
		watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y})
		if h.watches.menu == nil {
			t.Fatal("the menu did not open")
		}
		return h.watches.menu
	}
	pick := func(label string) {
		t.Helper()
		m := open()
		x, y := centreOf(m.ItemRect(menuRowNamed(t, m, label)))
		watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y})
		watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y, MousePressed: true, MouseDown: true})
		watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y})
	}
	cancel := func() { watchFrame(h, r, zenui.Input{Keys: []zenui.Key{zenui.KeyEscape}}) }

	m := open()
	if !m.Items()[menuRowNamed(t, m, "No stop")].Disabled || *m.Items()[menuRowNamed(t, m, "Stop when it changes")].Checked {
		t.Error("with no stop, the menu offers to remove one or ticks one")
	}
	menuRowNamed(t, m, "Stop") // the heading, with no condition
	cancel()

	pick("Stop when it changes")
	_, v := h.cur.e.FindView("score")
	if v.Stop.Cond.Op != debug.StopChanges || h.cur.e.StopCount() != 1 {
		t.Fatalf("after Stop when it changes the condition is %+v", v.Stop)
	}
	if h.PollLiveStop() {
		t.Error("a stop set from the menu fired at once")
	}
	m = open()
	if m.Items()[menuRowNamed(t, m, "No stop")].Disabled || !*m.Items()[menuRowNamed(t, m, "Stop when it changes")].Checked {
		t.Error("with the stop set, the menu does not tick it or offer to remove it")
	}
	menuRowNamed(t, m, "Stops when it changes") // the heading names the condition
	cancel()

	h.run("stop score == 7")
	m = open()
	menuRowNamed(t, m, "Stops when it == 7")
	if *m.Items()[menuRowNamed(t, m, "Stop when it changes")].Checked {
		t.Error("a stop on a value ticks Stop when it changes")
	}
	cancel()

	pick("No stop")
	if _, v := h.cur.e.FindView("score"); v.Stop.Armed() {
		t.Errorf("after No stop the condition is %+v", v.Stop)
	}
}

// A value that has just changed is shown as changed for a moment, and not the first time it is
// seen nor once the moment has passed.
func TestWatchesNoteAValueThatJustChanged(t *testing.T) {
	var w watchWindow
	t0 := time.Unix(1000, 0)
	for i, c := range []struct {
		value string
		after time.Duration
		want  bool
	}{
		{"1", 0, false},                            // first seen
		{"1", 100 * time.Millisecond, false},       // the same
		{"2", time.Second, true},                   // changed
		{"2", time.Second + watchFlash/2, true},    // still within the moment
		{"2", time.Second + watchFlash + 1, false}, // the moment has passed
		{"3", 5 * time.Second, true},
	} {
		if got := w.noteValue("score", c.value, t0.Add(c.after)); got != c.want {
			t.Errorf("step %d (%q after %v): changed %v, want %v", i, c.value, c.after, got, c.want)
		}
	}
	if w.noteValue("other", "9", t0.Add(5*time.Second)) {
		t.Error("another variable, first seen, is shown as changed")
	}
}

// The debugger reads a symbol file it is given, says in its transcript what was read, and hands
// the answer back; a file that cannot be read is said too. A symbol file is known by its name.
func TestHUDLoadSymbolsReportsWhatWasRead(t *testing.T) {
	h, _ := machineHUD(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "my game.sym") // a space in the name
	if err := os.WriteFile(path, []byte("start\t\tEQU 08000H\nscore\t\tEQU 09000H\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	said := h.LoadSymbols(path)
	if !strings.Contains(said, "2 symbol(s) read") || h.engine().SymbolCount() != 2 {
		t.Fatalf("the answer is %q, %d symbols in the engine", said, h.engine().SymbolCount())
	}
	n := len(h.cur.scroll)
	if n < 2 || h.cur.scroll[n-2] != "> sym "+path || !strings.Contains(h.cur.scroll[n-1], "2 symbol(s) read") {
		t.Errorf("the transcript ends %q", h.cur.scroll[max(0, n-2):])
	}
	said = h.LoadSymbols(filepath.Join(dir, "missing.sym"))
	if !strings.Contains(said, "error") || h.engine().SymbolCount() != 2 {
		t.Errorf("a file that is not there: %q, %d symbols", said, h.engine().SymbolCount())
	}

	for name, want := range map[string]bool{
		"game.sym": true, "GAME.SYM": true, "/a/b/game.map": true, "game.tap": false, "sym": false, "game.sym.txt": false, "game.z80": false,
	} {
		if isSymbolFile(name) != want {
			t.Errorf("%s is a symbol file: %v, want %v", name, !want, want)
		}
	}
	// File > Open offers them, in a set of their own
	found := false
	for _, s := range fileOpenSets() {
		if s.Name == "Symbol files" && len(s.Exts) == len(symbolFileExts) {
			found = true
		}
	}
	if !found {
		t.Error("File > Open has no set for symbol files")
	}
	for _, e := range symbolFileExts {
		if isOpenableFile("x." + e) {
			t.Errorf(".%s is taken for a file the machine loads", e)
		}
	}
}

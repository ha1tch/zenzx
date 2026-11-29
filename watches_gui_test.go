//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ha1tch/zenui"

	"github.com/ha1tch/zenzx/pkg/debug"
)

const watchW, watchH = 1000, 700

// watchesOn is a debugger with a machine, some bytes in its memory to look at, and no window.
func watchesOn(t *testing.T) (*debugHUD, *ZenZX, *paintRenderer) {
	t.Helper()
	h, zx := machineHUD(t)
	h.theme = zenui.DefaultTheme() // the colours the window draws in, as the real HUD has them
	zx.Debug().WriteMem(0x9000, []byte{0x34, 0x12, 0x78, 0x56, 0x03})
	zx.Debug().WriteMem(0x9020, []byte("ZENZX\x00"))
	return h, zx, &paintRenderer{}
}

// frame draws the window and then gives it the pointer, as a frame of the program does (the
// other way round, but the menu wants to have been drawn before it is given a click).
func watchFrame(h *debugHUD, r *paintRenderer, in zenui.Input) bool {
	r.fills, r.texts = nil, nil
	h.watches.Draw(r, h.theme, h.cur.e, watchW, watchH)
	return h.watches.Update(r, in, h.cur.e, watchW, watchH)
}

func watchClick(h *debugHUD, r *paintRenderer, rect zenui.Rect) bool {
	x, y := centreOf(rect)
	used := watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y, MousePressed: true, MouseDown: true})
	watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y}) // the button comes up
	return used
}

// watchRowOf is the laid-out row of a view, or of a group's heading when view is "".
func watchRowOf(t *testing.T, h *debugHUD, group, view string) watchRow {
	t.Helper()
	for _, row := range h.watches.rows {
		if row.view == nil && view == "" && row.group.Name == group {
			return row
		}
		if row.view != nil && view != "" && row.view.Name == view {
			return row
		}
	}
	t.Fatalf("the window has no row for group %q view %q", group, view)
	return watchRow{}
}

// The window is not there until it is asked for; showing a variable from the debugger shows it;
// listing and removing do not; and the menu's row and Alt+W turn it on and off.
func TestWatchesWindowIsShownByViewAndToggled(t *testing.T) {
	h, _, r := watchesOn(t)
	if h.WatchesShown() || watchFrame(h, r, zenui.Input{MouseX: 900, MouseY: 60}) || len(r.fills) != 0 {
		t.Fatal("the window is there before anything asked for it")
	}
	h.run("view")
	if h.WatchesShown() {
		t.Error("listing the views showed the window")
	}
	h.run("view 0x9000 u16 hex as score")
	if !h.WatchesShown() {
		t.Fatal("showing a variable did not show the window")
	}
	h.ToggleWatches()
	if h.WatchesShown() {
		t.Error("the toggle did not send it away")
	}
	h.run("view -score")
	if h.WatchesShown() {
		t.Error("removing a view showed the window")
	}
	h.ToggleWatches()
	if !h.WatchesShown() {
		t.Error("the toggle did not show it")
	}
	// with no views it says how to add one
	watchFrame(h, r, zenui.Input{})
	if !r.drew("view ADDR") || !r.drew("Watches") {
		t.Errorf("an empty window drew %q", r.texts)
	}
}

// The window draws each group's heading and, under it, its variables: name, value and type. The
// values are read from the machine every time it is drawn.
func TestWatchesWindowShowsGroupsAndLiveValues(t *testing.T) {
	h, zx, r := watchesOn(t)
	h.run("view 0x9000 u16 hex as score")
	h.run("view 0x9004 as lives")
	h.run("view 0x9020 asciiz as title in Game text")
	watchFrame(h, r, zenui.Input{})
	for _, piece := range []string{"Watches", "Variables", "Game text", "score", "$1234", "u16 hex", "lives", "3", "u8 dec", "title", `"ZENZX"`, "asciiz"} {
		if !r.drew(piece) {
			t.Errorf("the window did not draw %q: %q", piece, r.texts)
		}
	}
	if len(h.watches.rows) != 5 {
		t.Fatalf("%d rows, want two headings and three variables", len(h.watches.rows))
	}
	// in order, one under another, inside the frame
	for i, row := range h.watches.rows {
		f := h.watches.frame
		if row.rect.X < f.X || row.rect.X+row.rect.W > f.X+f.W || row.rect.Y < f.Y || row.rect.Y+row.rect.H > f.Y+f.H {
			t.Errorf("row %d %+v is outside the frame %+v", i, row.rect, f)
		}
		if i > 0 && row.rect.Y < h.watches.rows[i-1].rect.Y+h.watches.rows[i-1].rect.H {
			t.Errorf("row %d overlaps the one above", i)
		}
	}
	if f := h.watches.frame; f.X+f.W > watchW || f.X < watchW/2 || f.Y < 0 {
		t.Errorf("the window is first put at %+v, not at the top right", f)
	}

	zx.Debug().WriteMem(0x9000, []byte{0xCD, 0xAB})
	zx.Debug().WriteMem(0x9004, []byte{9})
	watchFrame(h, r, zenui.Input{})
	if !r.drew("$ABCD") || r.drew("$1234") || !r.drew("9") {
		t.Errorf("after the memory changed the window drew %q", r.texts)
	}
}

// A click on a group's heading folds it: its variables are no longer shown, and the heading says
// how many there are. A second click unfolds it. The other group is left as it is.
func TestWatchesGroupsFoldAndUnfold(t *testing.T) {
	h, _, r := watchesOn(t)
	h.run("view 0x9000 u16 hex as score")
	h.run("view 0x9004 as lives")
	h.run("view 0x9020 asciiz as title in Game text")
	watchFrame(h, r, zenui.Input{})

	if !watchClick(h, r, watchRowOf(t, h, "Variables", "").rect) {
		t.Fatal("the click on the heading was not taken")
	}
	g, _ := h.cur.e.FindView("score")
	if !g.Collapsed {
		t.Fatal("the group did not fold")
	}
	watchFrame(h, r, zenui.Input{})
	if len(h.watches.rows) != 3 || r.drew("$1234") || r.drew("lives") || !r.drew("Variables (2)") || !r.drew(`"ZENZX"`) {
		t.Errorf("folded: %d rows, drew %q", len(h.watches.rows), r.texts)
	}
	watchClick(h, r, watchRowOf(t, h, "Variables", "").rect)
	watchFrame(h, r, zenui.Input{})
	if g.Collapsed || len(h.watches.rows) != 5 || !r.drew("$1234") || r.drew("Variables (2)") {
		t.Errorf("unfolded: %d rows, drew %q", len(h.watches.rows), r.texts)
	}
}

// menuRowNamed is the index of the menu's row with a label.
func menuRowNamed(t *testing.T, m *zenui.Menu, label string) int {
	t.Helper()
	if m == nil {
		t.Fatalf("no menu is open (looking for %q)", label)
	}
	for i, it := range m.Items() {
		if it.Label == label {
			return i
		}
	}
	t.Fatalf("the menu has no row %q", label)
	return -1
}

// A click on a variable's type opens a menu, and choosing a row of it changes the type: the
// width and the base of a number each on its own, the three kinds of text, the length of a
// fixed array, and Remove. The rows that fit the type as it is are ticked, and the bases are
// not offered for text.
func TestWatchesTypeMenuChangesTheType(t *testing.T) {
	h, _, r := watchesOn(t)
	h.run("view 0x9000 as score")
	watchFrame(h, r, zenui.Input{})

	choose := func(label string) {
		t.Helper()
		if h.watches.menu == nil {
			row := watchRowOf(t, h, "", "score")
			x, y := centreOf(row.typeRect)
			if !watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y, MousePressed: true, MouseDown: true}) || h.watches.menu == nil {
				t.Fatalf("a click on the type did not open the menu (for %q)", label)
			}
			watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y}) // the button comes up; the menu is drawn
		}
		i := menuRowNamed(t, h.watches.menu, label)
		x, y := centreOf(h.watches.menu.ItemRect(i))
		watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y}) // the pointer moves onto the row
		watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y, MousePressed: true, MouseDown: true})
		watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y})
		if h.watches.menu != nil {
			t.Fatalf("choosing %q left the menu open", label)
		}
	}
	typeNow := func() string {
		_, v := h.cur.e.FindView("score")
		if v == nil {
			return "(removed)"
		}
		return v.TypeString()
	}
	valueNow := func() string {
		_, v := h.cur.e.FindView("score")
		return h.cur.e.FormatView(*v)
	}

	for _, c := range []struct{ label, typ, value string }{
		{"16 bits", "u16 dec", "4660"},
		{"Hexadecimal", "u16 hex", "$1234"},
		{"32 bits", "u32 hex", "$56781234"},
		{"BCD", "u32 bcd", "56781234"},
		{"Binary", "u32 bin", "%01010110 01111000 00010010 00110100"},
		{"8 bits", "u8 bin", "%00110100"},
		{"Decimal", "u8 dec", "52"},
		{"Fixed (array of char)", "char 8", `"4.xV...."`},
		{"One character fewer", "char 7", `"4.xV..."`},
		{"One character more", "char 8", `"4.xV...."`},
		{"ASCIIZ (ends at a zero)", "asciiz", `"4.xV."`},
		{"Pascal (length first)", "pascal", `"..."`},
		{"16 bits", "u16 dec", "4660"}, // back to a number: the base it had is kept
	} {
		choose(c.label)
		if typeNow() != c.typ {
			t.Errorf("after %q the type is %s, want %s", c.label, typeNow(), c.typ)
		}
		if c.value != `"..."` && valueNow() != c.value {
			t.Errorf("after %q the value is %s, want %s", c.label, valueNow(), c.value)
		}
	}

	// what the menu shows of the type as it is: u16 dec
	row := watchRowOf(t, h, "", "score")
	x, y := centreOf(row.typeRect)
	watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y, MousePressed: true, MouseDown: true})
	items := h.watches.menu.Items()
	ticked := func(label string) bool {
		it := items[menuRowNamed(t, h.watches.menu, label)]
		return it.Checked != nil && *it.Checked
	}
	if !ticked("16 bits") || ticked("8 bits") || !ticked("Decimal") || ticked("Hexadecimal") || ticked("ASCIIZ (ends at a zero)") {
		t.Error("the menu's ticks are not those of u16 dec")
	}
	if items[menuRowNamed(t, h.watches.menu, "Decimal")].Disabled || !items[menuRowNamed(t, h.watches.menu, "One character more")].Disabled {
		t.Error("for a number, the bases should be offered and the array's length not")
	}
	// the menu has the pointer while it is open, wherever the pointer is
	if !watchFrame(h, r, zenui.Input{MouseX: 5, MouseY: watchH - 5}) {
		t.Error("with its menu open the window did not keep the pointer")
	}
	// a click away from it closes it and changes nothing
	watchFrame(h, r, zenui.Input{MouseX: 5, MouseY: watchH - 5, MousePressed: true, MouseDown: true})
	if h.watches.menu != nil || typeNow() != "u16 dec" {
		t.Errorf("a click away left the menu open or changed the type to %s", typeNow())
	}

	choose("ASCIIZ (ends at a zero)")
	watchFrame(h, r, zenui.Input{MouseX: x, MouseY: y, MousePressed: true, MouseDown: true})
	if !h.watches.menu.Items()[menuRowNamed(t, h.watches.menu, "BCD")].Disabled {
		t.Error("for text, a base is offered")
	}
	watchFrame(h, r, zenui.Input{Keys: []zenui.Key{zenui.KeyEscape}})
	if h.watches.menu != nil {
		t.Error("Escape did not close the menu")
	}

	choose("Remove")
	if typeNow() != "(removed)" || h.cur.e.ViewCount() != 0 {
		t.Errorf("after Remove there are %d views", h.cur.e.ViewCount())
	}
}

// The window is carried by its title and stays within the screen; its corner buttons make it
// small, whole again, and send it away; and it has the pointer while the pointer is over it, and
// not otherwise.
func TestWatchesWindowIsDraggedMinimisedAndClosed(t *testing.T) {
	h, _, r := watchesOn(t)
	h.run("view 0x9000 as score")
	watchFrame(h, r, zenui.Input{})
	w := &h.watches
	start := w.frame

	if watchFrame(h, r, zenui.Input{MouseX: 10, MouseY: watchH - 10, MousePressed: true, MouseDown: true}) {
		t.Error("a click away from the window was taken by it")
	}
	if !watchFrame(h, r, zenui.Input{MouseX: start.X + start.W/2, MouseY: start.Y + start.H - 3}) {
		t.Error("the pointer over the window was not taken by it")
	}

	// take hold of the title and carry it
	gx, gy := w.title.X+20, w.title.Y+w.title.H/2
	watchFrame(h, r, zenui.Input{MouseX: gx, MouseY: gy, MousePressed: true, MouseDown: true})
	if !w.dragging {
		t.Fatal("a press on the title did not take hold of the window")
	}
	watchFrame(h, r, zenui.Input{MouseX: gx - 300, MouseY: gy + 120, MouseDown: true})
	watchFrame(h, r, zenui.Input{MouseX: gx - 300, MouseY: gy + 120}) // let go
	watchFrame(h, r, zenui.Input{})
	if w.dragging || w.frame.X != start.X-300 || w.frame.Y != start.Y+120 || w.frame.W != start.W {
		t.Errorf("carried 300 left and 120 down from %+v, the window is at %+v", start, w.frame)
	}
	// carried far off the screen, down and to the left, it hangs over the edges and leaves the end
	// of its title inside: the corner buttons and, before them, room to take hold of it
	gx, gy = w.title.X+20, w.title.Y+w.title.H/2
	watchFrame(h, r, zenui.Input{MouseX: gx, MouseY: gy, MousePressed: true, MouseDown: true})
	watchFrame(h, r, zenui.Input{MouseX: -5000, MouseY: 9000, MouseDown: true})
	watchFrame(h, r, zenui.Input{MouseX: -5000, MouseY: 9000})
	watchFrame(h, r, zenui.Input{})
	if w.frame.X >= 0 || w.minBtn.X < watchGrab || w.closeBtn.X+w.closeBtn.W > w.frame.X+w.frame.W ||
		w.frame.Y+w.title.H != watchH || w.frame.Y+w.frame.H <= watchH {
		t.Errorf("carried off the bottom left, the window is at %+v with its buttons from %d", w.frame, w.minBtn.X)
	}
	// and it can be taken hold of there, by what is left of the title
	watchFrame(h, r, zenui.Input{MouseX: w.minBtn.X - 10, MouseY: w.title.Y + 4, MousePressed: true, MouseDown: true})
	if !w.dragging {
		t.Fatal("the piece of the title left inside does not take hold of the window")
	}
	watchFrame(h, r, zenui.Input{MouseX: 400, MouseY: 200, MouseDown: true})
	watchFrame(h, r, zenui.Input{MouseX: 400, MouseY: 200})

	// small, and whole again
	whole := w.frame.H
	watchClick(h, r, w.minBtn)
	watchFrame(h, r, zenui.Input{})
	if !w.minimised || w.frame.H >= whole || w.frame.H != w.title.H || r.drew("score") {
		t.Errorf("made small, the window is %d high (title %d) and drew %q", w.frame.H, w.title.H, r.texts)
	}
	watchClick(h, r, w.minBtn)
	watchFrame(h, r, zenui.Input{})
	if w.minimised || w.frame.H != whole || !r.drew("score") {
		t.Errorf("made whole, the window is %d high, want %d", w.frame.H, whole)
	}

	// sent away; the views stay, and it comes back whole
	watchClick(h, r, w.closeBtn)
	if h.WatchesShown() || h.cur.e.ViewCount() != 1 {
		t.Errorf("closed: shown %v, %d views", h.WatchesShown(), h.cur.e.ViewCount())
	}
	if watchFrame(h, r, zenui.Input{MouseX: 400, MouseY: 210}) || len(r.fills) != 0 {
		t.Error("the closed window drew or took the pointer")
	}
	h.ToggleWatches()
	watchFrame(h, r, zenui.Input{})
	if !r.drew("score") {
		t.Error("shown again, the variable is not there")
	}
}

// More variables than fit are scrolled with the wheel, and the window is never taller than its
// share of the screen; a long value is cut, and the columns are wide enough for what is shown.
func TestWatchesWindowScrollsAndCutsLongValues(t *testing.T) {
	h, _, r := watchesOn(t)
	for i := 0; i < 60; i++ {
		h.run(fmt.Sprintf("view %04X as v%02d", 0x9000+i, i))
	}
	watchFrame(h, r, zenui.Input{})
	w := &h.watches
	if w.frame.H > watchH*6/10 || w.contentH <= w.body.H {
		t.Fatalf("with 60 variables the window is %d high in a screen of %d (content %d)", w.frame.H, watchH, w.contentH)
	}
	if !r.drew("v00") {
		t.Error("the first variable is not shown at the top")
	}
	over := zenui.Input{MouseX: w.body.X + 10, MouseY: w.body.Y + 10}
	down := over
	down.WheelY = -3
	watchFrame(h, r, down)
	if w.scroll <= 0 {
		t.Fatal("the wheel did not scroll the window")
	}
	for i := 0; i < 100; i++ {
		watchFrame(h, r, down)
	}
	if w.scroll != w.contentH-w.body.H {
		t.Errorf("scrolled to the end, the offset is %d, want %d", w.scroll, w.contentH-w.body.H)
	}
	last := watchRowOf(t, h, "", "v59")
	if last.rect.Y+last.rect.H > w.body.Y+w.body.H {
		t.Errorf("at the end the last variable is below the body: %+v in %+v", last.rect, w.body)
	}
	up := over
	up.WheelY = 500
	watchFrame(h, r, up)
	if w.scroll != 0 {
		t.Errorf("scrolled back, the offset is %d", w.scroll)
	}

	if cutTo("short", 12) != "short" || cutTo("0123456789ABCDEF", 12) != "0123456789.." || len(cutTo(strings.Repeat("x", 80), watchMaxValueChars)) != watchMaxValueChars {
		t.Error("a long value is not cut to its column")
	}
	// a 32-bit binary number is the widest value there is, and is shown whole
	h.run("view -")
	h.run("view 0x9000 u32 bin as wide")
	watchFrame(h, r, zenui.Input{})
	if !r.drew("%01010110 01111000 00010010 00110100") {
		t.Errorf("32 bits in binary are not shown whole: %q", r.texts)
	}
	if _, v := h.cur.e.FindView("wide"); v == nil || v.Kind != debug.ViewLong {
		t.Error("the view is not there")
	}
}

//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"strconv"
	"time"

	"github.com/ha1tch/zenui"

	"github.com/ha1tch/zenzx/pkg/debug"
)

// The Watches window: the debugger's views (pkg/debug/views.go), the variables a person wants
// to keep an eye on, in a small window of their own that floats over the machine's picture. It
// is not part of the debugger's panel and does not need it open: the machine goes on running
// under it, and the values are read from its memory every frame. Like the tape deck it is
// carried by dragging it (by its title), and its corner buttons make it small or send it away.
// Carried near a border of the window it is taken to it, and carried on past it hangs over the
// border, as far as leaves a piece of its title inside to take hold of.
//
// The variables are in groups, each under a heading that a click folds and unfolds. Each row is
// a name, its value and its type; a click on the type opens a menu that changes it: a number of
// 8, 16 or 32 bits in decimal, hexadecimal, binary or BCD, or text that ends at a zero byte
// (ASCIIZ), that has its length in its first byte (a Pascal string), or of a fixed number of
// characters (a C array of char). Variables are added with the debugger's view command, which
// also shows the window; the menu removes one.
//
// What an IDE's watch window does besides, this one does too: a value that has just changed is
// shown in another colour for a moment; a variable can have a stop condition (the debugger's
// stop command, or "Stop when it changes" in the menu), which is marked on its row as a
// breakpoint is and written under it; and the variable whose condition stopped the program is
// picked out until the program runs again.
//
// It draws with the debugger's own font and theme, through a zenui.Renderer.

const (
	watchScale         = 2  // the text's scale, as the debugger's
	watchPad           = 6  // the room inside the frame and round the title, in device pixels
	watchMargin        = 12 // from the window's edges, where it is first put
	watchTop           = 44 // under the menu bar, where it is first put
	watchMinNameChars  = 6
	watchMaxNameChars  = 16
	watchMinValueChars = 12
	watchMaxValueChars = 36 // the longest a number is: 32 bits in binary
	watchSnap          = 12 // how near a border of the window an edge is taken to it, while it is carried
	watchGrab          = 40 // how much of the title is always left inside the window, to take hold of
	watchStopsWhen     = "stops when it "
	watchEmptyLine1    = "No variables yet. In the"
	watchEmptyLine2    = "debugger: view ADDR [TYPE]"
)

// watchFlash is how long a value that has just changed is shown in the colour of a change.
const watchFlash = 900 * time.Millisecond

// watchStopColour marks a variable that has a stop condition, as an IDE marks a breakpoint:
// the red of the palette the debugger's colours come from.
var watchStopColour = zenui.Colour{R: 0xf3, G: 0x8b, B: 0xa8, A: 0xff}

// watchRow is one row of the window's body as it was last laid out: a group's heading (view is
// nil), a variable, or under a variable that has one, its stop condition (cond).
type watchRow struct {
	rect     zenui.Rect
	group    *debug.ViewGroup
	view     *debug.View
	cond     bool
	typeRect zenui.Rect // the part of a variable's row that opens the menu
}

// watchSeen is the value a variable had when it was last drawn, and when it last changed.
type watchSeen struct {
	value   string
	changed time.Time
}

// watchWindow is the window's state. Its zero value is a window that is not shown.
type watchWindow struct {
	shown     bool
	minimised bool // only the title
	placed    bool // x and y have been set
	x, y      int  // the frame's corner, in device pixels

	dragging     bool
	grabX, grabY int // where in the frame the pointer took hold

	scroll     int    // how far the body is scrolled, in device pixels
	valueChars int    // the value column's width, which only grows while the views stay as they are
	hot        string // what the pointer is over: "close", "min", "g:<group>", "t:<view>" or ""

	// The menu that changes a variable's type, while it is open: the view it is for, and what
	// choosing each of its rows does.
	menu      *zenui.Menu
	menuView  string
	menuActs  []func(e *debug.Engine, v *debug.View)
	menuTicks []bool

	// seen is each variable's value as it was last drawn, by name, so that one that has just
	// changed can be shown as changed.
	seen map[string]watchSeen

	// The layout of the last frame.
	frame, title, body zenui.Rect
	closeBtn, minBtn   zenui.Rect
	lineH, charW       int
	nameChars          int
	typeChars          int
	contentH           int
	rows               []watchRow
}

// Show, Hide and Toggle put the window on the screen and take it off. Shown, it is whole.
func (w *watchWindow) Show() { w.shown, w.minimised = true, false }
func (w *watchWindow) Hide() { w.shown, w.dragging, w.menu, w.hot = false, false, nil, "" }
func (w *watchWindow) Toggle() {
	if w.shown {
		w.Hide()
	} else {
		w.Show()
	}
}

// viewsChanged tells the window that views were added, removed or changed outside it, so the
// value column is measured afresh.
func (w *watchWindow) viewsChanged() { w.valueChars = 0 }

// layout places the window's parts for a screen of this size, with the engine's views as they
// are now.
func (w *watchWindow) layout(r zenui.Renderer, e *debug.Engine, screenW, screenH int) {
	w.lineH = max(1, r.LineHeight(watchScale))
	w.charW = max(1, r.TextWidth("0", watchScale))
	rowH := w.lineH + 2

	// The columns: the longest name, the longest value seen, the longest type.
	w.nameChars, w.typeChars = watchMinNameChars, len("u16 hex")
	values := watchMinValueChars
	var groups []*debug.ViewGroup
	if e != nil {
		groups = e.ViewGroups()
	}
	for _, g := range groups {
		for _, v := range g.Views {
			w.nameChars = max(w.nameChars, len(v.Name))
			w.typeChars = max(w.typeChars, len(v.TypeString()))
			if !g.Collapsed {
				values = max(values, len(e.FormatView(v)))
				if v.Stop.Armed() { // its condition is written under it, from the value's column on
					values = max(values, len(watchStopsWhen)+len(v.StopString())-w.typeChars-2)
				}
			}
		}
	}
	w.nameChars = min(w.nameChars, watchMaxNameChars)
	w.valueChars = min(max(w.valueChars, values), watchMaxValueChars)

	innerChars := 2 + w.nameChars + 1 + w.valueChars + 2 + w.typeChars
	innerChars = max(innerChars, len(watchEmptyLine2)+1)
	width := min(innerChars*w.charW+2*watchPad, screenW)
	titleH := w.lineH + watchPad

	// The body's rows, from its top.
	w.rows = w.rows[:0]
	y := 0
	typeW := w.typeChars*w.charW + w.charW
	for _, g := range groups {
		w.rows = append(w.rows, watchRow{rect: zenui.Rect{Y: y, W: width - 2*watchPad, H: rowH}, group: g})
		y += rowH
		if g.Collapsed {
			continue
		}
		for i := range g.Views {
			row := watchRow{rect: zenui.Rect{Y: y, W: width - 2*watchPad, H: rowH}, group: g, view: &g.Views[i]}
			row.typeRect = zenui.Rect{X: width - 2*watchPad - typeW, Y: y, W: typeW, H: rowH}
			w.rows = append(w.rows, row)
			y += rowH
			if g.Views[i].Stop.Armed() {
				w.rows = append(w.rows, watchRow{rect: zenui.Rect{Y: y, W: width - 2*watchPad, H: rowH}, group: g, view: &g.Views[i], cond: true})
				y += rowH
			}
		}
	}
	if len(groups) == 0 {
		y = 2 * rowH // the two lines that say how to add one
	}
	w.contentH = y
	bodyH := min(w.contentH, max(rowH, (screenH*55/100-titleH)/rowH*rowH))
	height := titleH + bodyH + watchPad
	if w.minimised {
		height = titleH
	}

	// Where it is: at the top right to begin with. It may hang over the window's left, right
	// and bottom edges, as far as leaves a piece of its title inside to take hold of: at the
	// right, the title's beginning; at the left, its end, past the two corner buttons, which
	// would otherwise be all that was left and cannot be dragged by.
	if !w.placed {
		w.x, w.y, w.placed = screenW-width-watchMargin, watchTop, true
	}
	buttons := 2*w.lineH + 2 + watchPad/2
	w.x = min(max(w.x, buttons+watchGrab-width), screenW-watchGrab)
	w.y = min(max(w.y, 0), max(0, screenH-titleH))
	w.scroll = min(max(w.scroll, 0), max(0, w.contentH-bodyH))

	w.frame = zenui.Rect{X: w.x, Y: w.y, W: width, H: height}
	w.title = zenui.Rect{X: w.x, Y: w.y, W: width, H: titleH}
	side := w.lineH
	w.closeBtn = zenui.Rect{X: w.x + width - watchPad/2 - side, Y: w.y + (titleH-side)/2, W: side, H: side}
	w.minBtn = zenui.Rect{X: w.closeBtn.X - 2 - side, Y: w.closeBtn.Y, W: side, H: side}
	w.body = zenui.Rect{X: w.x + watchPad, Y: w.y + titleH, W: width - 2*watchPad, H: bodyH}
	if w.minimised {
		w.body.H = 0
	}
	for i := range w.rows {
		w.rows[i].rect.X += w.body.X
		w.rows[i].rect.Y += w.body.Y - w.scroll
		w.rows[i].typeRect.X += w.body.X
		w.rows[i].typeRect.Y += w.body.Y - w.scroll
	}
}

// Update gives the frame's pointer to the window. It returns true when the window is using it
// (the pointer is over it, it is being dragged, or its menu is open), so that the host keeps
// the click from what is under it. Draw has to have run since the menu was opened, as zenui's
// Menu needs: the host draws every frame.
func (w *watchWindow) Update(r zenui.Renderer, in zenui.Input, e *debug.Engine, screenW, screenH int) bool {
	if !w.shown {
		return false
	}
	w.layout(r, e, screenW, screenH)

	if w.menu != nil {
		switch w.menu.Update(in) {
		case zenui.Accepted:
			w.choose(e, w.menu.Result())
			w.menu = nil
		case zenui.Cancelled:
			w.menu = nil
		}
		return true
	}
	if w.dragging {
		if !in.MouseDown {
			w.dragging = false
		} else {
			// An edge that comes near a border of the window is taken to it; carried on past,
			// it lets go and the window hangs over the border.
			w.x = snapEdge(in.MouseX-w.grabX, w.frame.W, screenW)
			w.y = snapEdge(in.MouseY-w.grabY, w.frame.H, screenH)
		}
		return true
	}

	w.hot = ""
	if !w.frame.Contains(in.MouseX, in.MouseY) {
		return false
	}
	if in.WheelY != 0 && !w.minimised {
		w.scroll -= int(in.WheelY) * (w.lineH + 2) * 2
		w.scroll = min(max(w.scroll, 0), max(0, w.contentH-w.body.H))
	}
	switch {
	case w.closeBtn.Contains(in.MouseX, in.MouseY):
		w.hot = "close"
		if in.MousePressed {
			w.Hide()
		}
	case w.minBtn.Contains(in.MouseX, in.MouseY):
		w.hot = "min"
		if in.MousePressed {
			w.minimised = !w.minimised
		}
	case w.title.Contains(in.MouseX, in.MouseY):
		if in.MousePressed {
			w.dragging, w.grabX, w.grabY = true, in.MouseX-w.x, in.MouseY-w.y
		}
	case w.body.Contains(in.MouseX, in.MouseY):
		for _, row := range w.rows {
			if !row.rect.Contains(in.MouseX, in.MouseY) {
				continue
			}
			if row.view == nil {
				w.hot = "g:" + row.group.Name
				if in.MousePressed {
					row.group.Collapsed = !row.group.Collapsed
					w.viewsChanged()
				}
			} else if !row.cond && row.typeRect.Contains(in.MouseX, in.MouseY) {
				w.hot = "t:" + row.view.Name
				if in.MousePressed {
					w.openMenu(*row.view, row.typeRect)
				}
			}
			break
		}
	}
	return true
}

// snapEdge is where a window of a size goes along one axis when it is carried to pos: to the
// near border of the screen when its edge is within watchSnap of it, on either side, and to pos
// otherwise.
func snapEdge(pos, size, limit int) int {
	if pos >= -watchSnap && pos <= watchSnap {
		return 0
	}
	if far := pos + size - limit; far >= -watchSnap && far <= watchSnap {
		return limit - size
	}
	return pos
}

// openMenu opens the menu that changes the type of a view, under the part of its row that was
// pressed. Each row of the menu has what choosing it does to the view; a row that is the view's
// type as it stands is ticked.
func (w *watchWindow) openMenu(v debug.View, anchor zenui.Rect) {
	var items []zenui.Item
	w.menuView, w.menuActs, w.menuTicks = v.Name, nil, nil
	add := func(it zenui.Item, ticked bool, act func(e *debug.Engine, v *debug.View)) {
		w.menuTicks = append(w.menuTicks, ticked)
		w.menuActs = append(w.menuActs, act)
		items = append(items, it)
	}
	row := func(label string, ticked, disabled bool, change func(v *debug.View)) {
		add(zenui.Item{Label: label, Disabled: disabled}, ticked, func(_ *debug.Engine, v *debug.View) { change(v) })
	}
	number := !v.IsText()
	add(zenui.Item{Label: "Number", Title: true}, false, nil)
	for _, k := range []struct {
		label string
		kind  debug.ViewKind
	}{{"8 bits", debug.ViewByte}, {"16 bits", debug.ViewWord}, {"32 bits", debug.ViewLong}} {
		kind := k.kind
		row(k.label, v.Kind == kind, false, func(v *debug.View) { v.Kind = kind })
	}
	add(zenui.Item{Separator: true}, false, nil)
	for _, b := range []struct {
		label string
		base  debug.ViewBase
	}{{"Decimal", debug.BaseDec}, {"Hexadecimal", debug.BaseHex}, {"Binary", debug.BaseBin}, {"BCD", debug.BaseBCD}} {
		base := b.base
		row(b.label, number && v.Base == base, !number, func(v *debug.View) { v.Base = base })
	}
	add(zenui.Item{Label: "Text", Title: true}, false, nil)
	row("ASCIIZ (ends at a zero)", v.Kind == debug.ViewStringZ, false, func(v *debug.View) { v.Kind = debug.ViewStringZ })
	row("Pascal (length first)", v.Kind == debug.ViewStringP, false, func(v *debug.View) { v.Kind = debug.ViewStringP })
	row("Fixed (array of char)", v.Kind == debug.ViewChars, false, func(v *debug.View) {
		v.Kind = debug.ViewChars
		if v.Len < 1 {
			v.Len = debug.DefaultViewLen
		}
	})
	fixed := v.Kind == debug.ViewChars
	row("One character more", false, !fixed || v.Len >= debug.MaxViewText, func(v *debug.View) { v.Len = min(v.Len+1, debug.MaxViewText) })
	row("One character fewer", false, !fixed || v.Len <= 1, func(v *debug.View) { v.Len = max(v.Len-1, 1) })
	// Its stop condition. One that compares it with a value is made with the debugger's stop
	// command, and is named here; the one that needs no value can be set from here.
	title := "Stop"
	if v.Stop.Armed() {
		title = "Stops when it " + v.StopString()
	}
	add(zenui.Item{Label: title, Title: true}, false, nil)
	add(zenui.Item{Label: "Stop when it changes"}, v.Stop.Cond.Op == debug.StopChanges, func(e *debug.Engine, v *debug.View) {
		e.SetStop(v.Name, debug.StopCond{Op: debug.StopChanges})
	})
	add(zenui.Item{Label: "No stop", Disabled: !v.Stop.Armed()}, false, func(e *debug.Engine, v *debug.View) {
		e.SetStop(v.Name, debug.StopCond{})
	})
	add(zenui.Item{Separator: true}, false, nil)
	add(zenui.Item{Label: "Remove"}, false, nil) // choose takes the view away
	for i := range items {
		if w.menuActs[i] != nil {
			items[i].Checked = &w.menuTicks[i]
		}
	}
	w.menu = zenui.NewMenu(zenui.MenuConfig{Items: items, Anchor: anchor})
}

// choose does what row i of the menu is for, to the view the menu was opened on.
func (w *watchWindow) choose(e *debug.Engine, i int) {
	if e == nil || i < 0 || i >= len(w.menuActs) {
		return
	}
	_, v := e.FindView(w.menuView)
	if v == nil {
		return // it was removed while the menu was open
	}
	if act := w.menuActs[i]; act != nil {
		act(e, v)
	} else {
		e.RemoveView(w.menuView)
	}
	w.viewsChanged()
}

// Draw draws the window, over everything the host has drawn before it.
func (w *watchWindow) Draw(r zenui.Renderer, th zenui.Theme, e *debug.Engine, screenW, screenH int) {
	if !w.shown {
		return
	}
	w.layout(r, e, screenW, screenH)

	// The frame: a soft edge of shadow, the panel, the title.
	r.FillRect(zenui.Rect{X: w.frame.X + 3, Y: w.frame.Y + 3, W: w.frame.W, H: w.frame.H}, zenui.Colour{A: 70})
	r.FillRect(w.frame, th.Panel)
	r.FillRect(w.title, th.Button)
	r.StrokeRect(w.frame, th.Border, 1)
	r.DrawText("Watches", w.title.X+watchPad, w.title.Y+(w.title.H-w.lineH)/2, watchScale, th.DirText)

	// The corner buttons: a bar (make it small) or a box (make it whole), and a cross.
	u := max(1, w.lineH/8)
	for _, b := range []struct {
		rect zenui.Rect
		name string
	}{{w.minBtn, "min"}, {w.closeBtn, "close"}} {
		if w.hot == b.name {
			r.FillRect(b.rect, th.ButtonHot)
		}
		in := zenui.Rect{X: b.rect.X + 2*u, Y: b.rect.Y + 2*u, W: b.rect.W - 4*u, H: b.rect.H - 4*u}
		switch {
		case b.name == "close":
			r.DrawLine(in.X, in.Y, in.X+in.W, in.Y+in.H, u, th.ButtonText)
			r.DrawLine(in.X, in.Y+in.H, in.X+in.W, in.Y, u, th.ButtonText)
		case w.minimised:
			r.StrokeRect(in, th.ButtonText, u)
		default:
			r.FillRect(zenui.Rect{X: in.X, Y: in.Y + in.H - u, W: in.W, H: u}, th.ButtonText)
		}
	}
	if w.minimised {
		return
	}

	r.Clip(w.body)
	textY := func(row zenui.Rect) int { return row.Y + (row.H-w.lineH)/2 }
	if len(w.rows) == 0 {
		r.DrawText(watchEmptyLine1, w.body.X, w.body.Y+1, watchScale, th.DimText)
		r.DrawText(watchEmptyLine2, w.body.X, w.body.Y+1+w.lineH+2, watchScale, th.DimText)
	}
	for _, row := range w.rows {
		if row.rect.Y+row.rect.H <= w.body.Y || row.rect.Y >= w.body.Y+w.body.H {
			continue
		}
		if row.view == nil {
			// A heading: a triangle, pointing at the name when the group is folded and down
			// at its rows when it is open; folded, it also says how many it holds.
			if w.hot == "g:"+row.group.Name {
				r.FillRect(row.rect, th.ButtonHot)
			}
			tx, ty := row.rect.X+u, row.rect.Y+(row.rect.H-7*u)/2
			for i := 0; i < 4; i++ {
				if row.group.Collapsed {
					r.FillRect(zenui.Rect{X: tx + i*u, Y: ty + i*u, W: u, H: (7 - 2*i) * u}, th.DirText)
				} else {
					r.FillRect(zenui.Rect{X: tx + i*u, Y: ty + 1*u + i*u, W: (7 - 2*i) * u, H: u}, th.DirText)
				}
			}
			label := row.group.Name
			if row.group.Collapsed {
				label += " (" + strconv.Itoa(len(row.group.Views)) + ")"
			}
			r.DrawText(label, row.rect.X+2*w.charW, textY(row.rect), watchScale, th.DirText)
			continue
		}
		v := *row.view
		x := row.rect.X + 2*w.charW
		if row.cond {
			// Under a variable that has one, its stop condition: in the stop's colour once it
			// has stopped the program, until the program runs again.
			col, words := th.DimText, watchStopsWhen
			if v.Hit {
				col, words = watchStopColour, "stopped: it "
			}
			x += (w.nameChars + 1) * w.charW
			r.DrawText(cutTo(words+v.StopString(), (row.rect.X+row.rect.W-x)/w.charW), x, textY(row.rect), watchScale, col)
			continue
		}
		if v.Hit {
			r.FillRect(row.rect, th.SelFill)
		}
		if v.Stop.Armed() { // the mark of a stop, where an IDE puts a breakpoint's
			r.FillRect(zenui.Rect{X: row.rect.X + u, Y: row.rect.Y + (row.rect.H-5*u)/2, W: 5 * u, H: 5 * u}, watchStopColour)
		}
		r.DrawText(cutTo(v.Name, w.nameChars), x, textY(row.rect), watchScale, th.DimText)
		x += (w.nameChars + 1) * w.charW
		value := e.FormatView(v)
		valueCol := th.Text
		if w.noteValue(v.Name, value, time.Now()) {
			valueCol = th.DirText // it has just changed
		}
		r.DrawText(cutTo(value, w.valueChars), x, textY(row.rect), watchScale, valueCol)
		typeCol := th.DimText
		if w.hot == "t:"+v.Name || (w.menu != nil && w.menuView == v.Name) {
			r.FillRect(row.typeRect, th.ButtonHot)
			typeCol = th.ButtonText
		}
		r.DrawText(v.TypeString(), row.typeRect.X+w.charW/2, textY(row.rect), watchScale, typeCol)
	}
	r.ClipEnd()

	if w.menu != nil {
		w.menu.Draw(r, screenW, screenH, th)
	}
}

// noteValue records the value a variable is drawn with, and reports whether it changed a
// moment ago: within watchFlash of now. The first value seen of a variable is no change.
func (w *watchWindow) noteValue(name, value string, now time.Time) bool {
	if w.seen == nil {
		w.seen = map[string]watchSeen{}
	}
	s, known := w.seen[name]
	if known && s.value != value {
		s.changed = now
	}
	s.value = value
	w.seen[name] = s
	return !s.changed.IsZero() && now.Sub(s.changed) < watchFlash
}

// cutTo is s in no more than n characters, the last two of a longer one given to "..".
func cutTo(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 2 {
		return s[:max(n, 0)]
	}
	return s[:n-2] + ".."
}

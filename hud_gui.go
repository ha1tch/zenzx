//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/ha1tch/zendis/pkg/disasm"
	"github.com/ha1tch/zenui"
	"github.com/ha1tch/zenui/zenuiraylib"
	"github.com/ha1tch/zenzx/pkg/debug"
	"github.com/ha1tch/zenzx/pkg/debugcmd"
	"github.com/ha1tch/zenzx/pkg/fonts"
	"github.com/ha1tch/zenzx/pkg/settingsconfig"
)

// The debugger HUD: a command line drawn over the running machine, the same
// engine and grammar as the standalone zendbg CLI (pkg/debug + pkg/debugcmd),
// with a scrollback pane, a one-line input, and a row of pixel-art transport
// buttons in the dock icon's style. It is one surface over the shared engine,
// so a HUD transcript matches a CLI transcript (the workbench's idea 1, see
// docs/proposals/workbench.md).
//
// Following the demoOverlay pattern (gui_demo_overlay.go): the emulator keeps
// running every frame; only keyboard input to the machine is gated while the
// HUD owns the frame. The HUD draws with the BDF font system (zenuiraylib.BDFText), never
// raylib's own font: in the font chosen for the program when that is a monospaced one, and in
// fonts.SinclairNarrow when it is not (SetFont), since a transcript is columns of text.

const (
	hudMaxScrollback = 200 // lines kept
	hudVisibleLines  = 16  // lines shown in the pane

	// The panel's height as a fraction of the screen: default, and the clamp
	// the resize gripper enforces.
	hudDefaultFrac = 0.50
	hudMinFrac     = 0.22
	hudMaxFrac     = 0.80

	// hudGripZone is how many device pixels above and below the panel's top
	// edge count as "hovering the gripper".
	hudGripZone = 10
)

// hudSession is one machine's own debugger state: its engine (breakpoints,
// watches, decode target) and its own scrollback. A machine keeps its session
// across HUD open/close and across dock flips, so each machine has its own
// command history and breakpoints -- switching to another machine shows that
// machine's buffer, not a shared one.
type hudSession struct {
	e      *debug.Engine
	scroll []string
}

// debugHUD is the overlay. It keeps one hudSession per machine and shows the
// session of whichever machine it is currently attached to. The host gives it
// a machine to attach to and toggles it with a key.
type debugHUD struct {
	active bool

	zx       *ZenZX                 // the machine currently shown
	sessions map[*ZenZX]*hudSession // per-machine state
	cur      *hudSession            // the attached machine's session
	caption  string                 // "Machine N · <title>", shown in the HUD

	text     *zenuiraylib.BDFText
	renderer zenuiraylib.Renderer
	theme    zenui.Theme
	// fontName is the face the text is in: the program's font when that is monospaced, else
	// Sinclair Narrow (SetFont).
	fontName fonts.Name
	// colours is the highlighting of the assembler and the machine code in the transcript
	// (hud_highlight_gui.go): a flavour of the palette, or off.
	colours hudColours
	// lineGap is the room added between the lines of the transcript, in device pixels: 0 as
	// the font is drawn, up to settingsconfig.MaxDebugLineGap.
	lineGap int
	// runBudget is the most instructions one run executes before it stops by itself, for
	// every machine's engine; 0 is the engine's own default (debug.DefaultRunBudget).
	runBudget int

	// watches is the Watches window (watches_gui.go): the views of the machine the HUD is
	// attached to, floating over the picture whether the debugger's panel is open or not.
	watches watchWindow
	// hotButton is the button of the row the pointer is over (its sprite's name), or empty.
	hotButton string

	input []rune // current input line (shared: only the front machine takes input)

	// pending is a script the `script FILE` verb loaded for the attached machine, until the
	// window's loop takes it (TakeScript) and ticks it against that machine.
	pending *hudScript
	// modelName names a machine's model for a script's wait-boot (its boot baseline); the
	// window sets it, since the deck knows the models.
	modelName func(*ZenZX) string

	// transport button sprites, parsed once.
	sprites map[string][16]iconRow

	// Slide animation (matches the dock's easeInOutCubic over menuBarSlideTime).
	// anim is the eased 0..1 position: 0 fully hidden (off the bottom edge), 1
	// fully shown. opening says which way it is heading while in motion. The
	// HUD is drawn whenever anim > 0, so the close animation finishes on screen.
	anim      float32
	opening   bool
	animStart time.Time

	// Resize: the panel's height as a fraction of the screen, draggable by the
	// gripper on its top edge, clamped to [hudMinFrac, hudMaxFrac]. gripGlow is
	// the gripper's eased 0..1 appearance, fading in while the pointer is near
	// the top edge or a drag is in progress. resizing is true during a drag.
	heightFrac float32
	gripGlow   float32
	resizing   bool
}

// Engine is a convenience alias so the field name reads naturally; the real
// type is pkg/debug.Engine.
type Engine = debug.Engine

// newDebugHUD builds an idle HUD attached to zx, in the Sinclair Narrow face
// until the host says which font the program is in (SetFont). A machine's code
// is decoded as its model's: Z80N for a Next, Z80 otherwise (hudTargetFor).
func newDebugHUD(zx *ZenZX) (*debugHUD, error) {
	face, err := fonts.SinclairNarrow()
	if err != nil {
		return nil, err
	}
	text := zenuiraylib.NewBDFText(face)
	h := &debugHUD{
		sessions:   make(map[*ZenZX]*hudSession),
		text:       text,
		renderer:   zenuiraylib.Renderer{Text: text},
		fontName:   fonts.NameSinclairNarrow,
		colours:    hudColoursMocha,
		theme:      zenui.DefaultTheme(),
		sprites:    parseTransportSprites(),
		heightFrac: hudDefaultFrac,
	}
	// The initial machine, captioned plainly; the host re-captions with the
	// machine's dock number/title when it attaches in -multi.
	h.AttachMachine(zx, "")
	return h, nil
}

// hudFontFor is the face the debugger's text is in when the program's font is chosen: that
// font when it is a monospaced one, so that registers, dumps and disassembly line up in
// columns, and Sinclair Narrow when it is not (or is no face the program has).
func hudFontFor(chosen fonts.Name) fonts.Name {
	if fonts.Monospaced(chosen) {
		return chosen
	}
	return fonts.NameSinclairNarrow
}

// SetFont tells the HUD which font the program is in, and the HUD changes its own face to
// match (hudFontFor). The host calls it every frame: it does nothing while the face is
// already the right one, so a font picked in Preferences shows in the debugger at once. A
// face that cannot be loaded leaves the HUD in the one it has.
func (h *debugHUD) SetFont(chosen fonts.Name) {
	if h == nil {
		return
	}
	want := hudFontFor(chosen)
	if want == h.fontName {
		return
	}
	face, err := fonts.Load(want)
	if err != nil {
		return
	}
	old := h.text
	h.text = zenuiraylib.NewBDFText(face)
	h.renderer = zenuiraylib.Renderer{Text: h.text}
	h.fontName = want
	if old != nil {
		old.Unload()
	}
}

// SetColours tells the HUD the choice of Preferences > Debugger > Colours. The host
// calls it every frame, as it does SetFont.
func (h *debugHUD) SetColours(c hudColours) {
	if h != nil {
		h.colours = c
	}
}

// SetLineGap tells the HUD the choice of Preferences > Debugger > Line spacing: the pixels
// added between the lines of the transcript, kept within 0 and the most the setting allows.
// The host calls it every frame, as it does SetFont.
func (h *debugHUD) SetLineGap(px int) {
	if h != nil {
		h.lineGap = min(max(px, 0), settingsconfig.MaxDebugLineGap)
	}
}

// SetRunBudget tells the HUD the choice of Preferences > Debugger > Run budget: the most
// instructions, in millions, that a run executes before it stops by itself. It is given to
// the engine of every machine, those there are and those to come. The host calls it every
// frame, as it does SetFont.
func (h *debugHUD) SetRunBudget(millions int) {
	if h == nil {
		return
	}
	n := min(max(millions, 1), settingsconfig.MaxDebugBudget) * 1_000_000
	if n == h.runBudget {
		return
	}
	h.runBudget = n
	for _, s := range h.sessions {
		s.e.SetRunBudget(n)
	}
}

// PollLiveStop is asked by the host after each frame the machine has run by itself, the
// debugger closed: whether a variable's stop condition has come true (pkg/debug/stops.go). When
// one has, the stop and the registers are written to the transcript as after a run, and the
// host opens the debugger, which is what stops the machine.
func (h *debugHUD) PollLiveStop() bool {
	if h == nil || h.cur == nil || h.cur.e == nil {
		return false
	}
	hit, ok := h.cur.e.PollStops()
	if !ok {
		return false
	}
	h.println(" stopped: " + debug.StopString(hit))
	h.println(debugcmd.RenderRegs(h.cur.e.Regs()))
	h.watches.Show()
	return true
}

// LoadSymbols reads a symbol file for the machine the HUD is attached to, as the sym command
// does and with the same lines in the transcript: the command, and how many symbols were read
// or why none were. It returns the answer, for a host that says it elsewhere too.
func (h *debugHUD) LoadSymbols(path string) string {
	if h == nil || h.cur == nil || h.cur.e == nil {
		return ""
	}
	h.println("> sym " + path)
	text, _, err := debugcmd.Exec(h.cur.e, debugcmd.Command{Verb: debugcmd.VerbSym, Args: []string{path}})
	if err != nil {
		text = " error: " + err.Error()
	}
	h.println(text)
	return strings.TrimSpace(text)
}

// ToggleWatches shows the Watches window, or sends it away when it is shown; WatchesShown
// says which. UpdateWatches gives it the frame's pointer and reports whether it used it, and
// DrawWatches draws it; the host calls both every frame, the debugger's panel open or not.
func (h *debugHUD) ToggleWatches() {
	if h != nil {
		h.watches.Toggle()
	}
}

func (h *debugHUD) WatchesShown() bool { return h != nil && h.watches.shown }

func (h *debugHUD) UpdateWatches(in zenui.Input, screenW, screenH int) bool {
	if h == nil || h.cur == nil {
		return false
	}
	return h.watches.Update(h.renderer, in, h.cur.e, screenW, screenH)
}

func (h *debugHUD) DrawWatches(screenW, screenH int) {
	if h == nil || h.cur == nil {
		return
	}
	h.watches.Draw(h.renderer, h.theme, h.cur.e, screenW, screenH)
}

// hudButton is a button of the HUD's row: the sprite it shows (hud_draw_gui.go), the word the
// status line says while the pointer is over it, and the command a press runs. A button is a
// shortcut for its command and nothing else, so that a press leaves in the transcript what
// typing the command leaves.
type hudButton struct {
	sprite, label, command string
}

// hudButtons is the row, left to right: run until a breakpoint, a watch or HALT; execute one
// instruction, which is an IDE's Step into (a CALL is followed into the routine it calls);
// reset the machine (the Machine menu's Reset, with its picture). There is no
// Pause, because the machine is paused for as long as the debugger is open, and no Stop,
// which in the Machine menu ends the machine.
var hudButtons = []hudButton{
	{"play", "Run", "run"},
	{"step", "Step into", "step"},
	{"recycle", "Reset", "reset"},
}

// The row's measures, in device pixels: the panel's padding, the scale the 16x16 sprites are
// drawn at, the gap between two buttons, and how far a button's face reaches round its sprite.
const (
	hudPad      = 12
	hudBtnScale = 2
	hudBtnGap   = 10
	hudBtnInset = 3
)

// buttonRects are the faces of the row's buttons, in the order of hudButtons, for a window
// screenH high. Draw draws them and UpdatePointer tests the pointer against them.
func (h *debugHUD) buttonRects(screenH int) []zenui.Rect {
	side := 16 * hudBtnScale
	y := h.panelTopY(screenH) + hudPad
	out := make([]zenui.Rect, len(hudButtons))
	for i := range hudButtons {
		x := hudPad + i*(side+hudBtnGap)
		out[i] = zenui.Rect{X: x - hudBtnInset, Y: y - hudBtnInset, W: side + 2*hudBtnInset, H: side + 2*hudBtnInset}
	}
	return out
}

// UpdatePointer gives the frame's pointer to the HUD: to the resize gripper first
// (UpdateResize), and then to the row of buttons, where the button under the pointer is lit
// and a press on it runs its command. It returns true when the HUD is using the pointer, so
// that the host keeps the click from anything behind it. Called by the host each frame while
// the HUD owns input.
func (h *debugHUD) UpdatePointer(in zenui.Input, screenW, screenH int) (usingPointer bool) {
	if h.UpdateResize(in, screenW, screenH) {
		h.hotButton = ""
		return true
	}
	h.hotButton = ""
	if !h.active || h.anim < 1 {
		return false // the buttons work once the panel is fully open, as the gripper does
	}
	for i, face := range h.buttonRects(screenH) {
		if !face.Contains(in.MouseX, in.MouseY) {
			continue
		}
		h.hotButton = hudButtons[i].sprite
		if in.MousePressed {
			h.run(hudButtons[i].command)
		}
		return true
	}
	return false
}

// hudTargetFor is the instruction set a machine's code is disassembled in: the Z80N's, the
// Z80 with the Next's extra instructions, while the machine is a Spectrum Next, and the Z80's
// for every other model. It is asked again before every command (run), since a machine can be
// switched to another model while its debugger keeps its breakpoints and its transcript.
func hudTargetFor(zx *ZenZX) disasm.Target {
	if zx != nil && zx.memory != nil && zx.memory.isNext {
		return disasm.TargetZ80N
	}
	return disasm.TargetZ80
}

// sessionFor returns the machine's session, creating it (with its own engine
// and empty scrollback) the first time.
func (h *debugHUD) sessionFor(zx *ZenZX) *hudSession {
	if s, ok := h.sessions[zx]; ok {
		return s
	}
	s := &hudSession{e: zx.Engine()}
	s.e.SetRunBudget(h.runBudget)
	h.sessions[zx] = s
	return s
}

// Active reports whether the HUD owns input and pauses the machine. It is true
// from the moment opening begins until closing begins -- i.e. it tracks intent,
// not the animation, so input and the pause engage immediately on open and
// release immediately on close.
func (h *debugHUD) Active() bool { return h != nil && h.active }

// Visible reports whether the HUD should be drawn this frame: true whenever any
// of it is on screen, including through the close animation after Active has
// gone false.
func (h *debugHUD) Visible() bool { return h != nil && (h.active || h.anim > 0) }

// Toggle opens the HUD if closed, or closes it if open, starting the matching
// slide animation.
func (h *debugHUD) Toggle() {
	if h == nil {
		return
	}
	if h.active {
		h.Close()
	} else {
		h.open()
	}
}

// open begins the show animation and engages input/pause at once.
func (h *debugHUD) open() {
	if h == nil || h.active {
		return
	}
	h.active = true
	h.opening = true
	h.animStart = time.Now()
}

// Close begins the hide animation; input/pause release at once, but the HUD
// keeps drawing until the slide-out finishes.
func (h *debugHUD) Close() {
	if h == nil || !h.active {
		return
	}
	h.active = false
	h.opening = false
	h.hotButton = ""
	h.animStart = time.Now()
	if h.cur != nil && h.cur.e != nil {
		h.cur.e.ClearHits() // the machine runs again: no variable is the one that stopped it
	}
	if h.zx != nil {
		h.zx.ResumeDebug() // a machine the gate held runs on from where it stopped
	}
}

// PollGateStop reports a stop the engine's gate made inside the machine's own frame
// (debugstop.go) -- a breakpoint, a watch or a condition that fired while the machine ran
// free -- once, printing it in the transcript and showing the Watches window. The machine
// stays held until the debugger closes.
func (h *debugHUD) PollGateStop() bool {
	if h == nil || h.zx == nil {
		return false
	}
	r, ok := h.zx.TakeDebugStop()
	if !ok {
		return false
	}
	h.println(" stopped: " + debug.StopString(r))
	if h.cur != nil && h.cur.e != nil {
		h.println(debugcmd.RenderRegs(h.cur.e.Regs()))
	}
	h.watches.Show()
	return true
}

// ForgetMachine drops a machine's debugger session when the machine is being torn down, so the HUD
// is not left pointing at a session whose machine is gone. If the HUD is currently showing that
// machine, it detaches from it. The machine's engine is the machine's own (it goes with it); this
// only forgets the HUD's scrollback and attachment.
func (h *debugHUD) ForgetMachine(zx *ZenZX) {
	if h == nil {
		return
	}
	if s, ok := h.sessions[zx]; ok {
		if h.cur == s {
			h.cur = nil
			h.zx = nil
		}
		delete(h.sessions, zx)
	}
}

// UpdateAnim advances the slide animation one frame. Called by the host every
// frame while the HUD is visible, using the same curve and duration as the dock
// (easeInOutCubic over menuBarSlideTime). anim goes 0->1 opening, 1->0 closing.
func (h *debugHUD) UpdateAnim() {
	if h == nil {
		return
	}
	t := float32(time.Since(h.animStart)) / float32(menuBarSlideTime)
	if t >= 1 {
		if h.opening {
			h.anim = 1
		} else {
			h.anim = 0
		}
		return
	}
	if h.opening {
		h.anim = easeInOutCubic(t)
	} else {
		h.anim = 1 - easeInOutCubic(t)
	}
}

// panelTopY is the device-pixel Y of the panel's top edge at the current
// height fraction and slide position, for the given screen height.
func (h *debugHUD) panelTopY(screenH int) int {
	panelH := int(float32(screenH) * h.heightFrac)
	slide := int(float32(panelH) * (1 - h.anim))
	return screenH - panelH + slide
}

// UpdateResize handles the top-edge resize gripper: it fades the gripper in
// while the pointer is near the top edge, starts a drag on a press there, and
// while dragging sets the panel height from the pointer, clamped to the min and
// max. Called by the host each frame while the HUD owns input, with that frame's pointer in
// in. It returns true
// when it is consuming the pointer (hovering the gripper or dragging), so the
// host can keep that click from reaching anything behind the HUD.
func (h *debugHUD) UpdateResize(in zenui.Input, screenW, screenH int) (usingPointer bool) {
	if h == nil || !h.active || h.anim < 1 {
		// Only resizable once fully open and settled.
		h.fadeGrip(false)
		return false
	}
	my := in.MouseY
	topY := h.panelTopY(screenH)
	near := my >= topY-hudGripZone && my <= topY+hudGripZone

	if h.resizing {
		// Drag in progress: the top edge follows the pointer; height is the
		// distance from there to the screen bottom, clamped.
		frac := float32(screenH-in.MouseY) / float32(screenH)
		if frac < hudMinFrac {
			frac = hudMinFrac
		}
		if frac > hudMaxFrac {
			frac = hudMaxFrac
		}
		h.heightFrac = frac
		if !in.MouseDown { // the button has come up
			h.resizing = false
		}
		h.fadeGrip(true)
		return true
	}

	if near && in.MousePressed {
		h.resizing = true
		h.fadeGrip(true)
		return true
	}
	h.fadeGrip(near)
	return near
}

// fadeGrip eases gripGlow toward 1 when the gripper should show, toward 0 when
// it should not -- a short per-frame approach, so it fades rather than snaps.
// The step is deliberately gentle so the grow/fade of the gripper and its edge
// line reads as a smooth reveal; it was halved (0.12 -> 0.06) to make the show
// and hide animations 100% slower (twice as long).
func (h *debugHUD) fadeGrip(show bool) {
	const step = 0.06
	if show {
		h.gripGlow += step
		if h.gripGlow > 1 {
			h.gripGlow = 1
		}
	} else {
		h.gripGlow -= step
		if h.gripGlow < 0 {
			h.gripGlow = 0
		}
	}
}

// AttachMachine re-points the engine at a machine, so the HUD debugs whichever
// machine is in front. The breakpoints and watches of the previous engine are
// not carried over -- a different machine is a different address space -- so a
// fresh engine is built. Called by the host when opening the HUD in -multi,
// where the front machine can be any of the several.
func (h *debugHUD) AttachMachine(zx *ZenZX, caption string) {
	if h == nil || zx == nil {
		return
	}
	h.zx = zx
	h.cur = h.sessionFor(zx) // its own engine + scrollback, kept across flips
	if caption != "" {
		h.caption = caption
	} else if h.caption == "" {
		h.caption = "machine"
	}
}

// println appends a line (possibly multi-line) to the attached machine's own
// scrollback, trimming to the cap.
func (h *debugHUD) println(s string) {
	if h.cur == nil {
		return
	}
	for _, ln := range strings.Split(s, "\n") {
		h.cur.scroll = append(h.cur.scroll, ln)
	}
	if len(h.cur.scroll) > hudMaxScrollback {
		h.cur.scroll = h.cur.scroll[len(h.cur.scroll)-hudMaxScrollback:]
	}
}

// engine is the attached machine's engine.
func (h *debugHUD) engine() *debug.Engine { return h.cur.e }

// HandleInput takes the frame's keystrokes while the HUD is active: typed characters go
// to the input line, Enter runs the command, Backspace edits. in is the frame's zenui.Input,
// which the host makes with hudInput (hudinput_gui.go): the HUD itself asks the windowing
// layer for nothing. A frame in which Alt is held arrives with no characters and no keys
// (Alt+D opened the HUD, and other Alt combos are system controls, so the "d" of the
// opening Alt+D never lands in the input line).
func (h *debugHUD) HandleInput(in zenui.Input) {
	if !h.active {
		return
	}
	for _, r := range in.Chars {
		if r >= 0x20 && r != 0x7F { // printable only
			h.input = append(h.input, r)
		}
	}
	backspace, enter := false, false
	for _, k := range in.Keys {
		backspace = backspace || k == zenui.KeyBackspace
		enter = enter || k == zenui.KeyEnter
	}
	if backspace && len(h.input) > 0 {
		h.input = h.input[:len(h.input)-1]
	}
	if enter {
		h.submit()
	}
}

// hudScript is a script loaded by the HUD's `script FILE` verb, with the machine it is for.
type hudScript struct {
	zx    *ZenZX
	sched *Scheduler
}

// TakeScript hands over a script the `script FILE` verb loaded, once; nil when there is none.
func (h *debugHUD) TakeScript() (*ZenZX, *Scheduler) {
	if h == nil || h.pending == nil {
		return nil, nil
	}
	p := h.pending
	h.pending = nil
	return p.zx, p.sched
}

// runScript is the HUD's own `script FILE` verb: it loads a .zen script to run against the
// attached machine from the next frame, and closes the window so that the machine runs. The
// script has the debugger (debug, wait-stop, resume: docs/DEBUGGING.md) and everything else a
// -script has; a stop it waits for holds the machine, and the window shows it on opening.
func (h *debugHUD) runScript(path string) {
	script, err := ParseScriptFile(path)
	if err != nil {
		h.println(" error: " + err.Error())
		return
	}
	h.pending = &hudScript{zx: h.zx, sched: NewScheduler(script, ScheduleConfig{
		ShotDir:    ".",
		ShotPrefix: "zenzx",
		Model:      h.model(),
	})}
	h.println(fmt.Sprintf(" script %s: %d actions, running", filepath.Base(path), len(script.Actions)))
	h.Close()
}

// model names the attached machine's model, or nothing when the window has not said.
func (h *debugHUD) model() string {
	if h.modelName == nil || h.zx == nil {
		return ""
	}
	return h.modelName(h.zx)
}

// submit runs the current input line.
func (h *debugHUD) submit() {
	line := strings.TrimSpace(string(h.input))
	h.input = h.input[:0]
	h.run(line)
}

// run runs one command line through the shared command layer, and writes it and what it
// answers to the transcript: a line typed and Enter, or a button's command.
func (h *debugHUD) run(line string) {
	if line == "" {
		return
	}
	h.println("> " + line)

	// The window's own verb: a script against the attached machine.
	if f := strings.Fields(line); len(f) == 2 && strings.EqualFold(f[0], "script") {
		h.runScript(f[1])
		return
	}

	// The machine's instruction set as it is now (the Z80N's while it is a Next), and a symbol's
	// name taken where an address goes.
	h.engine().SetTarget(hudTargetFor(h.zx))
	cmd, err := debugcmd.ParseFor(h.engine(), line)
	if err != nil {
		h.println(" error: " + err.Error())
		return
	}
	if cmd.Verb == debugcmd.VerbReset {
		h.zx.Reset()
		h.println(" machine reset")
		return
	}
	text, quit, err := debugcmd.Exec(h.engine(), cmd)
	if err != nil {
		h.println(" error: " + err.Error())
		return
	}
	if cmd.Verb == debugcmd.VerbView || cmd.Verb == debugcmd.VerbStop {
		// The Watches window follows the views, and showing a variable, or putting a stop
		// condition on one, shows the window.
		h.watches.viewsChanged()
		if len(cmd.Args) > 0 && !strings.HasPrefix(cmd.Args[0], "-") {
			h.watches.Show()
		}
	}
	if quit {
		// Close, and not just giving the keyboard back: the panel has to slide away too.
		h.Close()
		return
	}
	if text != "" {
		h.println(text)
	}
}

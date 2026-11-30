//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"context"
	"fmt"

	"github.com/ha1tch/zenui"
	"github.com/ha1tch/zenzx/pkg/fetch"
)

// Help and Tools > Manuals (PDF) with no manual beside the program: a small modal asks whether
// to download it from the release's page on GitHub, the download runs on a goroutine of its
// own (the machine keeps running; a notice says how it went), and the manual opens from the
// folder it was saved to, where the next asking finds it (manualfetch.go). A build that is not a
// release has no manual of its own, so its rows open the releases page in the browser, as
// before.

type manualAsk struct {
	active bool
	fresh  bool   // opened this frame: the click that chose the menu row is not an answer
	title  string // the manual's row label
	slug   string
	size   string // what the person is told about it

	panel          zenui.Rect
	noBtn, yesBtn  zenui.Rect
	mouseX, mouseY int
}

type manualAskResult int

const (
	manualAskPending manualAskResult = iota
	manualAskYes
	manualAskNo
)

func (a *manualAsk) open(title, slug string) {
	a.title, a.slug = title, slug
	a.active = true
	a.fresh = true
}

func (a *manualAsk) Active() bool { return a != nil && a.active }

func (a *manualAsk) layout(r zenui.Renderer, screenW, screenH int) {
	lh := r.LineHeight(1)
	pad := lh
	pw := screenW * 3 / 5
	if pw < 320 {
		pw = 320
	}
	if pw > screenW-2*pad {
		pw = screenW - 2*pad
	}
	ph := pad*2 + r.LineHeight(2) + lh*3 + pad*2 + lh + pad
	px := (screenW - pw) / 2
	py := (screenH - ph) / 2
	a.panel = zenui.Rect{X: px, Y: py, W: pw, H: ph}
	bw := (pw - 3*pad) / 2
	bh := lh + pad
	by := py + ph - pad - bh
	a.noBtn = zenui.Rect{X: px + pad, Y: by, W: bw, H: bh}
	a.yesBtn = zenui.Rect{X: px + pad*2 + bw, Y: by, W: bw, H: bh}
}

func (a *manualAsk) Draw(r zenui.Renderer, screenW, screenH int, theme zenui.Theme) {
	if !a.active {
		return
	}
	a.paint(r, screenW, screenH, theme)
}

func (a *manualAsk) paint(r zenui.Renderer, screenW, screenH int, theme zenui.Theme) {
	a.layout(r, screenW, screenH)
	lh := r.LineHeight(1)
	pad := lh
	r.FillRect(zenui.Rect{W: screenW, H: screenH}, zenui.ScaleAlpha(theme.Backdrop, zenui.ModalBackdropDarkening))
	r.FillRect(a.panel, zenui.ScaleAlpha(theme.Panel, zenui.ModalPanelOpacity))
	r.StrokeRect(a.panel, theme.Border, 1)
	x := a.panel.X + pad
	y := a.panel.Y + pad
	r.DrawText(a.title, x, y, 2, theme.Text)
	y += r.LineHeight(2) + pad
	r.DrawText("This manual is not beside the program.", x, y, 1, theme.DimText)
	y += lh
	r.DrawText("Download it from the release's page on GitHub and open it?", x, y, 1, theme.DimText)
	y += lh
	r.DrawText("It is kept, and opens from here next time.", x, y, 1, theme.DimText)
	hot := func(rec zenui.Rect) zenui.Colour {
		if rec.Contains(a.mouseX, a.mouseY) {
			return theme.ButtonHot
		}
		return theme.Button
	}
	drawBtn := func(rec zenui.Rect, label string) {
		r.FillRect(rec, hot(rec))
		r.StrokeRect(rec, theme.Border, 1)
		r.DrawText(label, rec.X+(rec.W-r.TextWidth(label, 1))/2, rec.Y+(rec.H-lh)/2, 1, theme.ButtonText)
	}
	drawBtn(a.noBtn, "Not now")
	drawBtn(a.yesBtn, "Download and Open")
}

// Update takes the open dialog's input; Escape or a click outside is No.
func (a *manualAsk) Update(in zenui.Input) manualAskResult {
	if !a.active {
		return manualAskPending
	}
	if a.fresh {
		a.fresh = false // the menu's own click, still pressed this frame
		return manualAskPending
	}
	a.mouseX, a.mouseY = in.MouseX, in.MouseY
	if pressed(in, zenui.KeyEscape) {
		a.active = false
		return manualAskNo
	}
	if in.MousePressed {
		switch {
		case a.noBtn.Contains(in.MouseX, in.MouseY), !a.panel.Contains(in.MouseX, in.MouseY):
			a.active = false
			return manualAskNo
		case a.yesBtn.Contains(in.MouseX, in.MouseY):
			a.active = false
			return manualAskYes
		}
	}
	return manualAskPending
}

// manualFetcher runs the downloads the dialog agreed to, one at a time, and reports.
type manualFetcher struct {
	ask       manualAsk
	done      chan manualFetched
	running   bool
	open      func(string)                                               // the system's opener (openURL)
	fetchFile func(context.Context, fetch.Request) (fetch.Result, error) // fetch.File; a test's stand-in
}

type manualFetched struct {
	title, path string
	got         string // the version the manual is of; not the program's when it fell back
	err         error
}

func newManualFetcher(open func(string)) *manualFetcher {
	return &manualFetcher{done: make(chan manualFetched, 1), open: open, fetchFile: fetch.File}
}

// Request is the menu row: the manual beside the program opens at once, and so does one of any
// version downloaded before; otherwise it is asked about.
func (m *manualFetcher) Request(zx *ZenZX, title, slug string) {
	if p := findManual(version, slug, manualDirs()); p != "" {
		openManual(version, slug, manualDirs(), m.open)
		return
	}
	if dir, err := manualsDir(); err == nil {
		if p := newestLocalManual(slug, dir); p != "" {
			m.open(p)
			return
		}
	}
	if m.running {
		zx.notice("A manual is still downloading")
		return
	}
	m.ask.open(title, slug)
}

// Update runs the dialog and starts a download it agreed to; Poll reports a finished one.
func (m *manualFetcher) Update(zx *ZenZX, in zenui.Input) {
	if m.ask.Update(in) != manualAskYes {
		return
	}
	dir, err := manualsDir()
	if err != nil {
		zx.notice("No folder for the manuals: %v", err)
		return
	}
	title, slug := m.ask.title, m.ask.slug
	m.running = true
	zx.notice("Downloading %s...", title)
	go func() {
		path, got, err := fetchManual(context.Background(), version, slug, dir, m.fetchFile)
		m.done <- manualFetched{title: title, path: path, got: got, err: err}
	}()
}

// Poll opens a manual whose download finished; once a frame. When nothing could be fetched --
// no network, nothing on the page -- the releases page opens in the browser instead, and the
// notice says why, so the row always leads somewhere.
func (m *manualFetcher) Poll(zx *ZenZX) {
	select {
	case r := <-m.done:
		m.running = false
		if r.err != nil {
			zx.notice("%s: could not be downloaded (%v); opening the releases page", r.title, r.err)
			m.open(manualReleases + "/latest")
			return
		}
		if r.got != version {
			zx.notice("%s: this build's release has none; opened the %s manual, saved to %s", r.title, r.got, r.path)
		} else {
			zx.notice("%s saved to %s", r.title, r.path)
		}
		m.open(r.path)
	default:
	}
}

// String is for a test's eyes.
func (m *manualFetcher) String() string {
	return fmt.Sprintf("running=%v asking=%v", m.running, m.ask.active)
}

//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ha1tch/zenui"
	"github.com/ha1tch/zenzx/pkg/fetch"
)

// The Manuals row: a manual beside the program opens at once; one that is not there is asked
// about, and Yes downloads it into the manuals folder and opens it from there, where the next
// asking finds it without asking again. No leaves things as they are.
func TestManualRowAsksDownloadsAndOpensFromTheFolderNextTime(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(manualsDirEnv, dir)
	saved := version
	version = "0.51.1"
	t.Cleanup(func() { version = saved })

	var opened []string
	m := newManualFetcher(func(s string) { opened = append(opened, s) })
	pdf := []byte("%PDF-1.4\n")
	base := "https://github.com/ha1tch/zenzx/releases/download/v0.51.1/"
	m.fetchFile = func(_ context.Context, req fetch.Request) (fetch.Result, error) {
		if req.URLs[0] == base+"zenzx-0.51.1-debugging.pdf" {
			return fetch.Result{}, os.WriteFile(req.Dest, pdf, 0o644)
		}
		return fetch.Result{}, errors.New("not found") // no checksum list on this release
	}
	zx := NewZenZX(AudioBackendOto)

	m.Request(zx, "Debugging with ZenZX", "debugging")
	if !m.ask.Active() || len(opened) != 0 {
		t.Fatalf("a missing manual was not asked about: asking=%v opened=%q", m.ask.Active(), opened)
	}
	// The frame the row was clicked in is not an answer, even with the button still down.
	m.Update(zx, zenui.Input{MousePressed: true})
	if !m.ask.Active() {
		t.Fatal("the menu's own click answered the dialog")
	}
	// No: nothing happens.
	m.Update(zx, zenui.Input{Keys: []zenui.Key{zenui.KeyEscape}})
	if m.ask.Active() || m.running || len(opened) != 0 {
		t.Fatalf("after No: %s opened=%q", m, opened)
	}
	// Yes: the download runs, and the manual opens from the folder.
	m.Request(zx, "Debugging with ZenZX", "debugging")
	m.ask.layout(testNoopRenderer{}, 800, 600)
	m.Update(zx, zenui.Input{}) // the opening frame
	m.Update(zx, zenui.Input{MousePressed: true, MouseX: m.ask.yesBtn.X + 1, MouseY: m.ask.yesBtn.Y + 1})
	if !m.running {
		t.Fatal("Yes did not start the download")
	}
	deadline := time.Now().Add(3 * time.Second)
	for m.running && time.Now().Before(deadline) {
		m.Poll(zx)
		time.Sleep(5 * time.Millisecond)
	}
	want := filepath.Join(dir, "zenzx-0.51.1-debugging.pdf")
	if len(opened) != 1 || opened[0] != want {
		t.Fatalf("after the download opened %q, want %q", opened, want)
	}
	// Next time: no asking, opened from the folder.
	opened = nil
	m.Request(zx, "Debugging with ZenZX", "debugging")
	if m.ask.Active() || len(opened) != 1 || opened[0] != want {
		t.Errorf("the second asking: asking=%v opened=%q", m.ask.Active(), opened)
	}
}

// A build between releases has no manual of its own: the row asks, and Yes takes the page's
// newest (fetchManual's fallback). When nothing can be fetched at all, the releases page opens
// in the browser, so the row always leads somewhere.
func TestManualRowOfADevBuildAsksAndFallsBackToThePage(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(manualsDirEnv, dir)
	saved := version
	version = "0.51.1-3-gabc1234"
	t.Cleanup(func() { version = saved })
	var opened []string
	m := newManualFetcher(func(s string) { opened = append(opened, s) })
	m.fetchFile = func(_ context.Context, req fetch.Request) (fetch.Result, error) {
		return fetch.Result{}, errors.New("no network")
	}
	zx := NewZenZX(AudioBackendOto)
	m.Request(zx, "Scripts", "scripts")
	if !m.ask.Active() || len(opened) != 0 {
		t.Fatalf("a dev build did not ask: asking=%v opened=%q", m.ask.Active(), opened)
	}
	m.ask.layout(testNoopRenderer{}, 800, 600)
	m.Update(zx, zenui.Input{})
	m.Update(zx, zenui.Input{MousePressed: true, MouseX: m.ask.yesBtn.X + 1, MouseY: m.ask.yesBtn.Y + 1})
	deadline := time.Now().Add(3 * time.Second)
	for m.running && time.Now().Before(deadline) {
		m.Poll(zx)
		time.Sleep(5 * time.Millisecond)
	}
	if len(opened) != 1 || opened[0] != "https://github.com/ha1tch/zenzx/releases/latest" {
		t.Errorf("with nothing fetchable, opened %q, want the releases page", opened)
	}
	// A manual of another version already in the folder opens without asking.
	fallback := filepath.Join(dir, "zenzx-0.52.0-scripts.pdf")
	if err := os.WriteFile(fallback, []byte("%PDF-1.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	opened = nil
	m.Request(zx, "Scripts", "scripts")
	if m.ask.Active() || len(opened) != 1 || opened[0] != fallback {
		t.Errorf("with a fallback in the folder: asking=%v opened=%q", m.ask.Active(), opened)
	}
}

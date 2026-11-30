// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"bufio"
	"bytes"
	"image/gif"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runGIFScript runs a script on the halt-loop machine with its screenshots going to a fresh
// folder, for at most limit frames, and returns the folder, the scheduler and what was logged.
func runGIFScript(t *testing.T, text string, limit int) (string, *Scheduler, string) {
	t.Helper()
	zx := haltLoopMachine(t)
	script, err := parseScript(bufio.NewScanner(strings.NewReader(text)), "test.zen")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	SetLogOutput(&out)
	SetTraceOutput(&out) // the script's warnings
	t.Cleanup(func() { SetLogOutput(nil); SetTraceOutput(nil) })
	dir := t.TempDir()
	s := NewScheduler(script, ScheduleConfig{ShotDir: dir})
	for i := 0; i < limit && !s.QuitRequested(); i++ {
		s.Tick(zx)
		zx.RunFrame()
	}
	return dir, s, out.String()
}

func readGIF(t *testing.T, path string) *gif.GIF {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	g, err := gif.DecodeAll(f)
	if err != nil {
		t.Fatalf("%s is not a GIF: %v", path, err)
	}
	return g
}

// gif <name> frames=N every=K zoom=Z writes N frames, K machine frames apart, Z times life
// size, and the pace in the file is K machine frames of 2/100 s each.
func TestScriptGIFWritesTheRequestedAnimation(t *testing.T) {
	dir, s, out := runGIFScript(t, "5 gif anim frames=5 every=3 zoom=2\n1 quit\n", 200)
	if s.ExpectFailures() != 0 || strings.Contains(out, "warning") {
		t.Fatalf("the gif did not go well:\n%s", out)
	}
	if !s.QuitRequested() {
		t.Fatalf("the script did not get past the gif to its quit:\n%s", out)
	}
	g := readGIF(t, filepath.Join(dir, "anim.gif"))
	if len(g.Image) != 5 {
		t.Errorf("%d frames, want 5", len(g.Image))
	}
	if g.Config.Width != 512 || g.Config.Height != 384 {
		t.Errorf("%dx%d, want 512x384 (256x192 at zoom 2)", g.Config.Width, g.Config.Height)
	}
	for i, d := range g.Delay {
		if d != 6 {
			t.Errorf("frame %d lasts %d cs, want 6 (3 machine frames)", i, d)
		}
	}
}

// With no every= or zoom= the GIF is the window recorder's own: every second machine frame (25 a
// second, 4/100 s each), life size.
func TestScriptGIFDefaultsAreTheWindowRecorders(t *testing.T) {
	dir, _, out := runGIFScript(t, "0 gif plain.gif frames=4\n1 quit\n", 200)
	g := readGIF(t, filepath.Join(dir, "plain.gif"))
	if len(g.Image) != 4 || g.Config.Width != 256 || g.Config.Height != 192 {
		t.Errorf("%d frames of %dx%d, want 4 of 256x192:\n%s", len(g.Image), g.Config.Width, g.Config.Height, out)
	}
	for i, d := range g.Delay {
		if d != 4 {
			t.Errorf("frame %d lasts %d cs, want 4", i, d)
		}
	}
}

// The gif holds the timeline until the file is written and rebases after it: the action after
// it, one frame later by its own offset, runs after the recording's last frame and not before.
func TestScriptGIFHoldsTheTimeline(t *testing.T) {
	_, _, out := runGIFScript(t, "0 gif held frames=10 every=1\n1 shot after\n2 quit\n", 200)
	rec := strings.Index(out, "-> recording")
	done := strings.Index(out, "held.gif (10 frames")
	after := strings.Index(out, "after.png")
	if rec < 0 || done < 0 || after < 0 || !(rec < done && done < after) {
		t.Errorf("order wrong (recording %d, written %d, next action %d):\n%s", rec, done, after, out)
	}
}

// A wrong argument is a warning with the usage, nothing is written, and the script carries on.
func TestScriptGIFBadArguments(t *testing.T) {
	for _, tc := range []struct{ line, want string }{
		{"0 gif", "usage: gif"},
		{"0 gif a b", "more than one name"},
		{"0 gif a frames=0", "frames=0"},
		{"0 gif a frames=x", "is not a number"},
		{"0 gif a every=0", "every=0"},
		{"0 gif a zoom=0", "zoom=0"},
		{"0 gif a speed=2", "is not an option"},
		{"0 gif a frames=1000 zoom=8", "in memory"},
	} {
		dir, _, out := runGIFScript(t, tc.line+"\n1 quit\n", 20)
		if !strings.Contains(out, tc.want) {
			t.Errorf("%q: no %q in the log:\n%s", tc.line, tc.want, out)
		}
		if ents, _ := os.ReadDir(dir); len(ents) != 0 {
			t.Errorf("%q wrote %d file(s)", tc.line, len(ents))
		}
	}
}

// A recording that never fills, because the machine is not running frames, ends by timeout: it
// counts as a failure, writes nothing, and the script goes on to its next action.
func TestScriptGIFTimesOutWhenTheMachineStands(t *testing.T) {
	zx := haltLoopMachine(t)
	zx.paused = true
	script, err := parseScript(bufio.NewScanner(strings.NewReader("0 gif stuck frames=3\n1 quit\n")), "test.zen")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	SetTraceOutput(&out)
	t.Cleanup(func() { SetTraceOutput(nil) })
	dir := t.TempDir()
	s := NewScheduler(script, ScheduleConfig{ShotDir: dir})
	for i := 0; i < 2*(3*gifEvery+gifSlack) && !s.QuitRequested(); i++ {
		s.Tick(zx)
		zx.RunFrame()
	}
	if !strings.Contains(out.String(), "TIMED OUT") || s.ExpectFailures() != 1 || !s.QuitRequested() {
		t.Errorf("failures %d, quit %v:\n%s", s.ExpectFailures(), s.QuitRequested(), out.String())
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 0 {
		t.Errorf("a timed-out gif left %d file(s)", len(ents))
	}
}

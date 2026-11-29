//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The debugger's `script FILE` verb loads a .zen for the attached machine, hands it to the
// window's loop once, and closes the panel so that the machine runs; a file that does not parse
// is an error in the transcript and nothing is handed over.
func TestHUDScriptVerbLoadsAndCloses(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	h := openTestHUD()
	h.sessions = map[*ZenZX]*hudSession{}
	h.AttachMachine(zx, "test")
	h.modelName = func(*ZenZX) string { return "48k" }

	bad := filepath.Join(t.TempDir(), "bad.zen")
	if err := os.WriteFile(bad, []byte("0 no-such-verb\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.run("script " + bad)
	if m, s := h.TakeScript(); s != nil || m != nil {
		t.Error("a script that does not parse was handed over")
	}
	if !strings.Contains(strings.Join(h.cur.scroll, "\n"), "error:") {
		t.Error("the parse error is not in the transcript")
	}
	if !h.Active() {
		t.Error("a failed script closed the panel")
	}

	good := filepath.Join(t.TempDir(), "good.zen")
	if err := os.WriteFile(good, []byte("0 debug break $8005\nwait-stop\n0 debug regs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.run("script " + good)
	m, s := h.TakeScript()
	if s == nil || m != zx {
		t.Fatal("the script was not handed over for the attached machine")
	}
	if s.cfg.Model != "48k" {
		t.Errorf("the script's model is %q, want the machine's", s.cfg.Model)
	}
	if _, s2 := h.TakeScript(); s2 != nil {
		t.Error("the script was handed over twice")
	}
	if !strings.Contains(strings.Join(h.cur.scroll, "\n"), "3 actions") {
		t.Error("the transcript does not say the script loaded")
	}
	h.settle()
	if h.Active() {
		t.Error("the panel did not close so that the machine runs")
	}
}

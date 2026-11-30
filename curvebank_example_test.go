// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// examples/debugging/curvebank is a 128K program that renders 40 frames into banks 1, 3, 4, 6
// and 7. Its committed binary, run on a 128K machine, passes the committed pass/fail script,
// which reads every frame back out of its bank by PAGE:ADDR and compares it with the Python
// render's bytes and CRC. If the emulator's paging, the paged reads or the script verbs change
// what they do, or the example is rebuilt without its script, this is where it shows.
func TestCurvebankExampleChecksPass(t *testing.T) {
	dir, err := filepath.Abs("examples/debugging/curvebank")
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile(filepath.Join(dir, "debug", "curvebank-check.zen"))
	if err != nil {
		t.Skipf("the example is not in this tree: %v", err)
	}
	zx := NewZenZX(AudioBackendOto)
	if err := zx.Load128KROM("./rom/128-0.rom", "./rom/128-1.rom"); err != nil {
		t.Skipf("no 128K ROM: %v", err)
	}
	if err := zx.LoadBIN(filepath.Join(dir, "curvebank.bin"), 0x8000, 0x8000); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir) // the script names debug/curvebank.sym
	s, out := runScriptText(t, zx, string(script), 1500)
	if s.ExpectFailures() != 0 {
		t.Fatalf("%d checks failed:\n%s", s.ExpectFailures(), firstLines(out, "FAILED", 8))
	}
	if n := strings.Count(out, ": PASS"); n != 362 {
		t.Errorf("%d checks passed, want 362 (the script did not run to its end?)", n)
	}
}

// firstLines is the first n lines of text that contain word, for a failure message.
func firstLines(text, word string, n int) string {
	var keep []string
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, word) {
			keep = append(keep, l)
			if len(keep) == n {
				break
			}
		}
	}
	return strings.Join(keep, "\n")
}

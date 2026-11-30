// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"bufio"
	"bytes"
	"os"
	"strings"
	"testing"
)

// haltLoopMachine is a 48K machine with the ROM and, at 0x8000: LD SP,0x8100; EI; HALT;
// JP 0x8003 -- a loop that only passes 0x8005 when the frame interrupt wakes the HALT.
func haltLoopMachine(t *testing.T) *ZenZX {
	t.Helper()
	zx := NewZenZX(AudioBackendOto)
	rom48, err := resolveROMBytes("48.rom", "./rom")
	if err != nil {
		t.Fatal(err)
	}
	if err := zx.LoadROMBytes(rom48); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir() + "/halt.bin"
	if err := os.WriteFile(bin, []byte{0x31, 0x00, 0x81, 0xFB, 0x76, 0xC3, 0x03, 0x80}, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := zx.LoadBIN(bin, 0x8000, 0x8000); err != nil {
		t.Fatal(err)
	}
	zx.cpu.IM = 1
	return zx
}

// runScriptText parses a script and ticks the scheduler for at most limit frames, returning
// the scheduler and what the machine said.
func runScriptText(t *testing.T, zx *ZenZX, text string, limit int) (*Scheduler, string) {
	t.Helper()
	script, err := parseScript(bufio.NewScanner(strings.NewReader(text)), "test.zen")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	SetLogOutput(&out)
	t.Cleanup(func() { SetLogOutput(nil) })
	s := NewScheduler(script, ScheduleConfig{})
	for i := 0; i < limit && !s.QuitRequested(); i++ {
		s.Tick(zx)
		zx.RunFrame()
	}
	return s, out.String()
}

// A script sets a breakpoint with the debugger, wait-stop holds the timeline until the running
// machine reaches it (the interrupt has to wake the HALT first), and the machine stays held
// where it stopped: a debug regs after the stop shows PC at the breakpoint.
func TestScriptDebugBreakWaitStopHolds(t *testing.T) {
	zx := haltLoopMachine(t)
	s, out := runScriptText(t, zx, "0 debug break $8005\nwait-stop\n0 debug regs\n", 60)
	if s.ExpectFailures() != 0 {
		t.Fatalf("wait-stop failed:\n%s", out)
	}
	if !strings.Contains(out, "script: stopped: breakpoint") {
		t.Errorf("no stop reported:\n%s", out)
	}
	if !zx.DebugHeld() {
		t.Error("the machine is not held after the stop")
	}
	if pc := zx.Engine().Regs().PC; pc != 0x8005 {
		t.Errorf("held at PC %04X, want 8005", pc)
	}
	if !strings.Contains(out, "8005") {
		t.Errorf("debug regs after the stop did not print the PC:\n%s", out)
	}
}

// resume lets the held machine run again: after it, the loop passes the breakpoint once more
// and a second wait-stop sees a second stop.
func TestScriptResumeRunsAgain(t *testing.T) {
	zx := haltLoopMachine(t)
	s, out := runScriptText(t, zx, "0 debug break $8005\nwait-stop\n0 resume\nwait-stop\n", 120)
	if s.ExpectFailures() != 0 {
		t.Fatalf("a wait-stop failed:\n%s", out)
	}
	if n := strings.Count(out, "script: stopped: breakpoint"); n != 2 {
		t.Errorf("%d stops reported, want 2:\n%s", n, out)
	}
}

// A wait-stop that never comes times out as a failed expectation, and the machine runs on.
func TestScriptWaitStopTimesOut(t *testing.T) {
	zx := haltLoopMachine(t)
	s, out := runScriptText(t, zx, "wait-stop 5\n", 20)
	if s.ExpectFailures() != 1 {
		t.Errorf("expect failures %d, want 1:\n%s", s.ExpectFailures(), out)
	}
	if zx.DebugHeld() {
		t.Error("the machine is held after a timed-out wait-stop")
	}
}

// debug step holds the machine where the step ended, as the window's Step does.
func TestScriptDebugStepHolds(t *testing.T) {
	zx := haltLoopMachine(t)
	_, out := runScriptText(t, zx, "0 debug step\n", 3)
	if !zx.DebugHeld() {
		t.Errorf("the machine is not held after debug step:\n%s", out)
	}
	if pc := zx.Engine().Regs().PC; pc != 0x8003 {
		t.Errorf("after one step PC is %04X, want 8003", pc)
	}
}

// wait-mem on a value is a level: a condition that already holds ends the wait at once, rather
// than timing out while waiting for it to come true anew (a program past the mark before the
// script looked used to cost the 5 s timeout and a counted failure). changes stays an edge.
func TestScriptWaitMemEndsAtOnceWhenTheConditionAlreadyHolds(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	zx.Debug().WriteMem(0xC000, []byte{42})
	s, out := runScriptText(t, zx, "wait-mem $C000 == 42 timeout=10\nwait-mem $C000 changes timeout=5\n", 30)
	if s.ExpectFailures() != 1 {
		t.Fatalf("expect failures %d, want 1 (only the changes wait, on a byte nobody writes):\n%s", s.ExpectFailures(), out)
	}
	if !strings.Contains(out, "wait-mem matched $C000 == 42") && !strings.Contains(out, "matched") {
		t.Errorf("the wait on a value that already held did not match:\n%s", out)
	}
	if !strings.Contains(out, "waiting for $C000 (0xC000) changes") {
		t.Errorf("the changes wait did not start (its timing out is the one counted failure):\n%s", out)
	}
}

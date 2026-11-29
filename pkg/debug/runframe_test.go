// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debug

import "testing"

// RunFrame runs to the cycle budget and reports no stop when nothing traps: a loop of NOPs runs
// frame after frame. StopFrameEnd is returned with false.
func TestRunFrameRunsToBudgetWithoutStop(t *testing.T) {
	// NOP sled then JP back: runs forever with no breakpoint.
	e, _ := newEngineWith([]byte{0x00, 0x00, 0xC3, 0x00, 0x80}, 0x8000)
	reason, stopped := e.RunFrame(100)
	if stopped {
		t.Fatalf("RunFrame stopped (%v), want run to budget", StopString(reason))
	}
	fe, ok := reason.(StopFrameEnd)
	if !ok {
		t.Fatalf("reason %T, want StopFrameEnd", reason)
	}
	if fe.Cycles < 100 {
		t.Errorf("spent %d cycles, want >= the 100 budget", fe.Cycles)
	}
}

// A breakpoint traps inside a frame, with execution stopped at its address.
func TestRunFrameStopsOnBreakpoint(t *testing.T) {
	e, m := newEngineWith([]byte{0x00, 0x00, 0xC3, 0x00, 0x80}, 0x8000)
	e.AddBreak(0x8002)
	reason, stopped := e.RunFrame(10000)
	if !stopped {
		t.Fatal("RunFrame did not stop on the breakpoint")
	}
	bp, ok := reason.(StopBreakpoint)
	if !ok || bp.Addr != 0x8002 {
		t.Fatalf("reason %v, want breakpoint @8002", StopString(reason))
	}
	if m.pc != 0x8002 {
		t.Errorf("PC 0x%04X, want 0x8002 (stopped before the instruction)", m.pc)
	}
}

// HALT is not a stop in RunFrame: it idles to the cycle budget (unlike Run, which reports
// StopHalted). The budget is small so the test is quick.
func TestRunFrameHaltIdlesToFrameEnd(t *testing.T) {
	e, _ := newEngineWith([]byte{0x76}, 0x8000) // HALT
	reason, stopped := e.RunFrame(40)
	if stopped {
		t.Fatalf("RunFrame stopped on HALT (%v), want idle to budget", StopString(reason))
	}
	if _, ok := reason.(StopFrameEnd); !ok {
		t.Fatalf("reason %T, want StopFrameEnd", reason)
	}
}

// ArmContinue lets the first instruction run even when a breakpoint sits on the starting PC, so a
// continue from a hit makes progress rather than re-trapping at once.
func TestRunFrameArmContinueStepsOverStartingBreakpoint(t *testing.T) {
	// 0x8000: NOP; JP 0x8000 -- breakpoint on 0x8000 itself.
	e, m := newEngineWith([]byte{0x00, 0xC3, 0x00, 0x80}, 0x8000)
	e.AddBreak(0x8000)
	e.ArmContinue()
	reason, stopped := e.RunFrame(10000)
	// It should step over 0x8000 once, loop, and trap on 0x8000 the next time around.
	if !stopped {
		t.Fatal("expected to re-trap on the breakpoint after looping")
	}
	bp, ok := reason.(StopBreakpoint)
	if !ok || bp.Addr != 0x8000 {
		t.Fatalf("reason %v, want breakpoint @8000 on the second pass", StopString(reason))
	}
	if m.pc != 0x8000 {
		t.Errorf("PC 0x%04X, want 0x8000", m.pc)
	}
}

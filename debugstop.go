// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import "github.com/ha1tch/zenzx/pkg/debug"

// A machine stopped by its debug engine while running a frame of its own. The engine's gate
// (pkg/debug, gate.go) is asked before and after every instruction of RunFrame while anything is
// armed; when it answers with a stop the frame ends there and the machine is held: RunFrame runs
// nothing until ResumeDebug. The window opens the debugger on a held machine, a script's
// wait-stop returns, and a remote debugger's CONTINUE loop reports the stop (dzrp_adapter.go).

// holdForDebug records the gate's stop and holds the machine.
func (zx *ZenZX) holdForDebug(r debug.StopReason) {
	zx.debugHeld = true
	zx.debugStop = r
}

// DebugHeld reports whether the machine is held by a debug stop.
func (zx *ZenZX) DebugHeld() bool { return zx.debugHeld }

// TakeDebugStop returns the stop that holds the machine, once: the first caller after the stop
// gets it, later callers nil, so a front end reports a stop one time. The machine stays held.
func (zx *ZenZX) TakeDebugStop() (debug.StopReason, bool) {
	if !zx.debugHeld || zx.debugStop == nil {
		return nil, false
	}
	r := zx.debugStop
	zx.debugStop = nil
	return r, true
}

// ResumeDebug lets the machine run again from where it is, held or not. The next instruction
// is the one at PC -- a breakpoint's own, when a breakpoint stopped it, by the gate or by the
// debugger's own run -- so the engine is told this is a continue and lets that instruction run
// without trapping on it again.
func (zx *ZenZX) ResumeDebug() {
	zx.debugHeld = false
	zx.debugStop = nil
	if zx.engine != nil {
		zx.engine.ArmContinue()
	}
}

// SetDebugDriven says a remote debugger's CONTINUE loop is running the machine's frames (true)
// or has stopped (false). While it is, the front end's frame loop leaves the machine alone.
func (zx *ZenZX) SetDebugDriven(on bool) { zx.debugDriven.Store(on) }

// DebugDriven reports whether a remote debugger's CONTINUE loop is running the machine's frames.
func (zx *ZenZX) DebugDriven() bool { return zx.debugDriven.Load() }

// RunDebugFrame runs one frame under the gate for a driver that wants the stop back -- a remote
// debugger's CONTINUE -- rather than the hold: it resumes a held machine, runs the frame, and
// returns the stop if the gate fired, or false after a whole frame. The machine is held again
// after a stop, as RunFrame leaves it, until the next RunDebugFrame or ResumeDebug.
func (zx *ZenZX) RunDebugFrame() (debug.StopReason, bool) {
	if zx.debugHeld {
		zx.debugHeld = false
		zx.debugStop = nil
	}
	zx.RunFrame()
	if zx.debugHeld {
		return zx.debugStop, true
	}
	return debug.StopFrameEnd{Cycles: zx.cyclesPerFrame}, false
}

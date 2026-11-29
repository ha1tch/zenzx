// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debug

// RunFrame runs the CPU for up to cycles T-states, checking breakpoints, watches and view
// conditions after every instruction exactly as Run does, and returns the first stop together
// with whether it stopped. If no stop fires, it returns StopFrameEnd after the cycle budget is
// spent and reports false.
//
// This is the execution step a remote debugger's CONTINUE drives: while a session is continuing,
// the front end's per-frame tick calls RunFrame(cyclesPerFrame) in place of the machine's own run,
// so breakpoints are honoured per instruction without the process-global fetch hook (which an
// ensemble of machines cannot share). The front end still does the end-of-frame work (the
// interrupt at the top of the next frame, the ULA, the screen, audio) whichever ran the CPU --
// RunFrame only runs the CPU.
//
// HALT is not a stop here. A halted CPU waits for the frame's interrupt, which is the front end's
// end-of-frame job, so RunFrame lets a HALT idle to the cycle budget (zen80's Step burns 4
// T-states per halted M1, as on real hardware) rather than returning StopHalted the way Run does.
// A breakpoint still traps before the instruction at its address, and the first instruction of a
// frame always runs, so continuing from a hit does not re-trap at once -- the engine's existing
// rule, applied here with firstGlobal so it holds across the frame boundary of a single continue.
func (e *Engine) RunFrame(cycles int) (StopReason, bool) {
	e.reseedWatches()
	stops := e.reseedStops()
	spent := 0
	for spent < cycles {
		pc := e.m.PC()
		// Breakpoints gate instructions, but never the very first instruction after a continue
		// began, so a continue from a breakpoint makes progress. continueFirst is cleared by the
		// session the first time it is consumed (see the transport); within one RunFrame call the
		// gate is simply "not the first instruction of this frame unless continueFirst is set".
		if !e.frameFirst() && !e.m.Halted() { // halted: PC is past the HALT but nothing is fetched
			if _, ok := e.bps[pc]; ok {
				e.lastStop = StopBreakpoint{Addr: pc}
				return e.lastStop, true
			}
		}
		n := e.m.Step()
		if n <= 0 {
			n = 4 // defensive: never fail to advance the cycle count
		}
		spent += n
		if w, ok := e.checkWatches(pc); ok {
			e.lastStop = w
			return w, true
		}
		if stops {
			if s, ok := e.stopAfter(pc); ok {
				return s, true
			}
		}
	}
	e.lastStop = StopFrameEnd{Cycles: spent}
	return e.lastStop, false
}

// frameFirst reports whether the next instruction is the first the engine will run in a continue,
// so a breakpoint on the starting PC does not re-trap immediately. It consumes the one-shot flag:
// the first call in a continue returns true, every later call false, until the session arms it
// again for the next continue with ArmContinue.
func (e *Engine) frameFirst() bool {
	if e.continueFirst {
		e.continueFirst = false
		return true
	}
	return false
}

// ArmContinue marks the next instruction RunFrame runs as the first of a continue, so a breakpoint
// sitting on the current PC is stepped over once rather than trapping immediately. The transport
// calls this when a CONTINUE arrives, before the first RunFrame of that continue.
func (e *Engine) ArmContinue() { e.continueFirst = true }

// StopFrameEnd is a non-stop reason: RunFrame spent its whole cycle budget without a breakpoint,
// watch or condition. The front end does its end-of-frame work and, if still continuing, calls
// RunFrame again for the next frame.
type StopFrameEnd struct{ Cycles int }

func (StopFrameEnd) stopReason() {}

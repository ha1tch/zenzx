// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debug

// The gate: the engine's per-instruction checks offered to a front end that runs the CPU in its
// own frame loop -- the machine's real frame, with the interrupt at its top, the tape, the
// screen and the audio -- rather than in RunFrame's CPU-only loop. With it a breakpoint, a
// watch or a stop condition armed in the engine stops the machine wherever it is being run:
// free-running in the window, under a script, or under a remote debugger's CONTINUE.
//
// The front end calls BeginGatedFrame once at the top of a frame, then for each instruction
// GateBefore(pc) before it executes and GateAfter(pc) after. A true answer is a stop: the front
// end leaves the frame there and reports the reason. Armed says whether anything is armed, so a
// machine nobody is debugging pays one comparison per frame and nothing per instruction.

// Armed reports whether anything the gate checks is armed: a breakpoint, a watch, or a view
// with a stop condition.
func (e *Engine) Armed() bool {
	if len(e.bps) > 0 || len(e.watch) > 0 {
		return true
	}
	for _, g := range e.views {
		for i := range g.Views {
			if g.Views[i].Stop.Armed() {
				return true
			}
		}
	}
	return false
}

// BeginGatedFrame starts a frame the front end runs under the gate: watches and conditions are
// seeded from memory as it is, as RunFrame does at its start. It returns whether any condition
// is armed, which GateAfter then checks.
func (e *Engine) BeginGatedFrame() {
	e.reseedWatches()
	e.gateStops = e.reseedStops()
}

// GateBefore is asked before the instruction at pc executes: a breakpoint there stops, unless
// this is the first instruction of a continue (ArmContinue), which always runs so that a
// continue from a hit makes progress.
func (e *Engine) GateBefore(pc uint16) (StopReason, bool) {
	if e.frameFirst() {
		return nil, false
	}
	// A halted CPU has PC on the instruction after the HALT without having fetched it: a
	// breakpoint there waits for the interrupt to end the HALT and the handler to return.
	if e.m.Halted() {
		return nil, false
	}
	if _, ok := e.bps[pc]; ok {
		e.lastStop = StopBreakpoint{Addr: pc}
		return e.lastStop, true
	}
	return nil, false
}

// GateAfter is asked after the instruction that was at pc executed: a watched byte that
// changed, or a stop condition that came true, stops.
func (e *Engine) GateAfter(pc uint16) (StopReason, bool) {
	if w, ok := e.checkWatches(pc); ok {
		e.lastStop = w
		return w, true
	}
	if e.gateStops {
		if s, ok := e.stopAfter(pc); ok {
			return s, true
		}
	}
	return nil, false
}

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp

import (
	"sync"

	"github.com/ha1tch/zenzx/pkg/debug"
)

// Execution control (docs/proposals/dzenrp.md sections 4 and 5). CMD_CONTINUE acknowledges at
// once and the stop arrives later as NTF_PAUSE; CMD_PAUSE stops a running machine. While a session
// is continuing, frames are driven by RunFrame(cyclesPerFrame): in a real GUI run the front end's
// per-frame tick calls the pump, and in a headless or test run the session runs its own frame
// goroutine. Either way the engine checks breakpoints, watches and conditions per instruction, so
// there is no process-global fetch hook and an ensemble of machines can each continue independently.
//
// CMD_CONTINUE wire: bp1En(1) bp1Addr(2 LE) bp2En(1) bp2Addr(2 LE) altCmd(1) + 4 unused. The two
// optional breakpoints are temporary (DeZog uses them for step-over/step-out range ends); altCmd
// 0 is a plain continue (1 step-over, 2 step-out are a follow-on item). The reply is empty; the
// stop comes as NTF_PAUSE.

// defaultFrameCycles is the cycle budget per RunFrame call when the machine does not report its
// own (a test machine). 69888 is the 48K PAL frame; the real front end passes the machine's own
// cyclesPerFrame.
const defaultFrameCycles = 69888

// frameCycler is an optional Machine capability: the machine's own T-states per frame, so a 128K
// (70908) is driven at its real rate rather than the 48K default.
type frameCycler interface {
	CyclesPerFrame() int
}

// FrameRunner is an optional Machine capability: the machine runs a whole frame of its own under
// the engine's gate -- interrupt, tape, screen and audio included -- and reports the gate's stop
// (ZenZX's RunDebugFrame). The continue loop prefers it to the engine's CPU-only RunFrame, which
// gives the program no interrupts.
type FrameRunner interface {
	RunDebugFrame() (debug.StopReason, bool)
}

// DrivenMarker is an optional Machine capability beside FrameRunner: the machine is told when
// the session's CONTINUE loop starts and stops running its frames, so a front end that runs the
// machine's frames itself (the window with -dzrp-break=false) stands aside meanwhile rather than
// stepping the same CPU from two goroutines.
type DrivenMarker interface {
	SetDebugDriven(on bool)
}

// continuer holds a session's run state. It is created on the first CMD_CONTINUE and drives frames
// on its own goroutine until a stop, a pause, or the session ends.
type continuer struct {
	mu      sync.Mutex
	running bool
	stop    chan struct{} // closed to ask the frame loop to stop (CMD_PAUSE or session end)
	done    chan struct{} // closed when the frame loop has returned
}

// endRun stops a frame loop that is still running when the session ends -- the client went away
// mid-CONTINUE -- and waits for it to return, so no goroutine outlives the session running the
// machine. Its NTF_PAUSE goes to a closed connection, which is nothing.
func (s *Session) endRun() {
	if s.cont == nil {
		return
	}
	s.cont.askStop()
	<-s.cont.done
}

// askStop asks a running frame loop to stop and reports whether one was running. It is safe to
// call more than once; the second call finds running already false. It does not wait for the loop
// to unwind -- the loop sends its own NTF_PAUSE as it returns.
func (c *continuer) askStop() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.running {
		return false
	}
	c.running = false
	close(c.stop)
	return true
}

// handleContinue answers CMD_CONTINUE: it reads the two optional temporary breakpoints, arms them
// and the continue-first flag, acknowledges immediately, and starts the frame loop. The stop is
// reported later by NTF_PAUSE from the loop.
func (s *Session) handleContinue(cmd Command) error {
	e := engineOf(s.machine)
	if e == nil {
		// No engine: acknowledge and send an immediate "manual" pause so the client is not left
		// waiting for a stop that can never come.
		if err := WriteResponse(s.conn, cmd.Seq, nil); err != nil {
			return err
		}
		return s.sendPause(BreakManual, 0, "")
	}

	r := reader{b: cmd.Payload}
	bp1En := r.byte()
	bp1Addr := r.word()
	bp2En := r.byte()
	bp2Addr := r.word()
	// altCmd and the four unused bytes follow; v1 handles only a plain continue (altCmd 0). The
	// step-over/step-out variants are a follow-on item.

	// The two temporary breakpoints are CMD_CONTINUE's scratch range ends. They are entries in the
	// breakpoint table with the temp flag, dropped when this run stops, and never disturb a
	// permanent breakpoint at the same address.
	if bp1En != 0 {
		s.table().add(e, bp1Addr, true)
	}
	if bp2En != 0 {
		s.table().add(e, bp2Addr, true)
	}
	e.ArmContinue()

	if err := WriteResponse(s.conn, cmd.Seq, nil); err != nil {
		return err
	}
	s.startRun(e)
	return nil
}

// handlePause answers CMD_PAUSE: it stops the frame loop if one is running (the loop sends the
// NTF_PAUSE with the manual reason) and acknowledges. If nothing is running, it acknowledges and
// sends a manual NTF_PAUSE itself, which is what DeZog expects from a pause of an already-stopped
// machine.
func (s *Session) handlePause(cmd Command) error {
	if err := WriteResponse(s.conn, cmd.Seq, nil); err != nil {
		return err
	}
	if s.cont != nil && s.cont.askStop() {
		return nil // the frame loop will send NTF_PAUSE(manual) as it unwinds
	}
	return s.sendPause(BreakManual, 0, "")
}

// startRun launches the frame loop on its own goroutine. Each iteration runs one frame's worth of
// cycles; on a stop it drops the temporary breakpoints, sends NTF_PAUSE, and ends. A CMD_PAUSE
// closes the stop channel, which ends the loop with a manual reason.
func (s *Session) startRun(e *debug.Engine) {
	cycles := defaultFrameCycles
	if fc, ok := s.machine.(frameCycler); ok {
		if n := fc.CyclesPerFrame(); n > 0 {
			cycles = n
		}
	}
	// A machine that runs its own frames under the engine's gate (FrameRunner) is run that way:
	// the real frame, with its interrupt, tape, screen and audio, stopping where the gate says.
	// One without is run by the engine's CPU-only RunFrame, as the test machines are.
	runFrame := func() (debug.StopReason, bool) { return e.RunFrame(cycles) }
	if fr, ok := s.machine.(FrameRunner); ok {
		runFrame = fr.RunDebugFrame
	}
	driven := func(bool) {}
	if dm, ok := s.machine.(DrivenMarker); ok {
		driven = dm.SetDebugDriven
	}
	c := &continuer{running: true, stop: make(chan struct{}), done: make(chan struct{})}
	s.cont = c
	driven(true)
	// finish marks the loop no longer running, so a later CMD_PAUSE sends its own NTF_PAUSE
	// instead of closing an already-closed stop channel. It is idempotent with askStop.
	finish := func() {
		c.mu.Lock()
		c.running = false
		c.mu.Unlock()
	}
	go func() {
		defer close(c.done)
		defer driven(false)
		for {
			select {
			case <-c.stop:
				// CMD_PAUSE: running was already cleared by askStop. Drop temps and report manual.
				s.table().dropTemps(e)
				s.sendPause(BreakManual, 0, "")
				return
			default:
			}
			reason, stopped := runFrame()
			if stopped {
				finish()
				// Which kind of breakpoint stopped it is read before the temporaries go: a stop
				// at a temporary breakpoint with no permanent one there is DeZog's own step or
				// range end and is reported as reason 0, as the reference servers do; reported
				// as 2 (a breakpoint, which DeZog has none of at that address) DeZog continues
				// past its own step.
				num, addr, text := breakReasonOf(reason)
				if bp, ok := reason.(debug.StopBreakpoint); ok && num == BreakBreakpoint && s.table().onlyTemporaryAt(bp.Addr) {
					num = BreakNone
				}
				s.table().dropTemps(e)
				s.sendPause(num, addr, text)
				return
			}
			// StopFrameEnd: the front end would now do end-of-frame work (interrupt, ULA, screen,
			// audio). In a headless run there is no front end; the loop simply runs the next frame.
		}
	}()
}

// sendPause writes an NTF_PAUSE: reason number, break address (2 LE), the bank byte of that
// address (the bank in its slot plus one, as DeZog's long addresses count; 0 for a manual pause,
// which carries address 0 like the reference servers), then a 0-terminated reason string. DeZog
// matches the stop to its breakpoint by the long address, so a bank byte of 0 for a RAM address
// made it resume silently past every breakpoint (dezog-server.md 4.1).
func (s *Session) sendPause(reason byte, addr uint16, text string) error {
	var p buf
	p.byte(reason)
	p.word(addr)
	if reason == BreakManual {
		p.byte(0)
	} else {
		p.byte(bankByteFor(s.machine, addr))
	}
	p.str(text)
	return WriteNotification(s.conn, NtfPause, p.b)
}

// breakReasonOf maps an engine stop onto the DZRP break reason, address and text for NTF_PAUSE. A
// breakpoint is 2 with its address; a temporary breakpoint reports 0 (none), which is what DeZog
// expects for a range-end hit; a watchpoint-view condition is 4 (watch write) with its address; a
// user stop condition is 255 with the condition as text; HALT or a frame end that somehow reaches
// here is reported as 0.
func breakReasonOf(r debug.StopReason) (num byte, addr uint16, text string) {
	switch v := r.(type) {
	case debug.StopBreakpoint:
		return BreakBreakpoint, v.Addr, ""
	case debug.StopWatch:
		return BreakWatchWrite, v.Addr, ""
	case debug.StopCondition:
		if isDZRPWatchStop(v.Name) {
			// For a watchpoint, NTF_PAUSE's address is the WATCHED address, not the PC that wrote
			// it: DeZog maps that address back to the label it originally watched (it resolved the
			// label to an address when it sent CMD_ADD_WATCHPOINT; no symbol crosses the wire). The
			// watched address is encoded in the view's name (wp_XXXX).
			return BreakWatchWrite, watchAddrOf(v.Name), ""
		}
		return BreakOther, v.PC, debug.StopString(v)
	default:
		return BreakNone, 0, ""
	}
}

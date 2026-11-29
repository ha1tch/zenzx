// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"fmt"
	"strings"

	"github.com/ha1tch/zenzx/pkg/debugcmd"
)

// The debugger from a script: three verbs that give a .zen script the window's debugger on the
// same engine (docs/DEBUGGING.md).
//
//	debug <line>         a debugger command line, as typed in the window: break, watch, step,
//	                     run, regs, mem, dis, set, sym, view, stop ...
//	wait-stop [timeout]  a barrier: the timeline waits until a breakpoint, a watch or a stop
//	                     condition holds the machine (the gate, debugstop.go), then the stop and
//	                     the registers are printed and the machine stays held
//	resume               lets a held machine run again from where it stopped
//
// `debug run` is the debugger's own run: it runs the CPU on the spot until a stop or the run
// budget, the way the window's Run button does, and the machine stays held after it. To let the
// program run free again, with its interrupts and its frames, `resume`; a stop that comes then
// is what `wait-stop` waits for.

// defaultWaitStopTimeout is wait-stop's timeout: 5 s at 50 fps, as wait-mem's.
const defaultWaitStopTimeout = 250

// doDebug runs one debugger command line on the machine's engine and prints what the debugger
// would show. Results -- regs, mem, dis, info, the listings of break/watch/view/stop/sym -- are
// printed always, as dump-mem's are: they are what a caller reads. The rest obeys -quiet.
func (s *Scheduler) doDebug(zx *ZenZX, a Action) error {
	if len(a.Args) == 0 {
		return fmt.Errorf("usage: debug <debugger command line>")
	}
	line := strings.Join(a.Args, " ")
	e := zx.Engine()
	e.SetTarget(debugTargetFor(zx))
	cmd, err := debugcmd.ParseFor(e, line)
	if err != nil {
		return fmt.Errorf("debug %s: %v", line, err)
	}
	out, _, err := debugcmd.Exec(e, cmd)
	if err != nil {
		return fmt.Errorf("debug %s: %v", line, err)
	}
	if cmd.Verb == debugcmd.VerbRun || cmd.Verb == debugcmd.VerbStep {
		// The engine ran the CPU itself: the machine is held where it stopped, as after a gate
		// stop, until resume lets its frames run again.
		zx.holdForDebug(e.LastStop())
	}
	if out == "" {
		s.logf("script: debug %s", line)
		return nil
	}
	if isDebugResult(cmd.Verb) {
		sayf("%s\n", strings.TrimRight(out, "\n"))
	} else {
		s.logf("script: debug %s\n%s", line, strings.TrimRight(out, "\n"))
	}
	return nil
}

// isDebugResult says which verbs' output is a result to print always, not a diagnostic.
func isDebugResult(v debugcmd.Verb) bool {
	switch v {
	case debugcmd.VerbRegs, debugcmd.VerbMem, debugcmd.VerbDis, debugcmd.VerbInfo,
		debugcmd.VerbRun, debugcmd.VerbStep:
		return true
	}
	return false
}

// doResume lets a held machine run again.
func (s *Scheduler) doResume(zx *ZenZX, a Action) error {
	zx.ResumeDebug()
	s.logf("script: frame %d -> resume", s.frame)
	return nil
}

// beginWaitStop arms the wait-stop barrier with its timeout.
func (s *Scheduler) beginWaitStop(a Action) error {
	timeout := defaultWaitStopTimeout
	if len(a.Args) > 0 {
		v := strings.TrimPrefix(a.Args[0], "timeout=")
		t, err := parseOffset(v)
		if err != nil {
			return fmt.Errorf("invalid timeout %q: %v", v, err)
		}
		timeout = t
	}
	s.waitStopActive = true
	s.waitStopElapsed = 0
	s.waitStopTimeout = timeout
	s.waitStopLine = a.Line
	s.logf("script: waiting for a stop (timeout %d frames)", timeout)
	return nil
}

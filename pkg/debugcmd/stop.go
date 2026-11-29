// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debugcmd

import (
	"fmt"
	"strings"

	"github.com/ha1tch/zenzx/pkg/debug"
)

// The stop command: a condition on a variable that stops a run when it comes true
// (pkg/debug/stops.go).
//
//	stop NAME OP VALUE     stop when the variable is (==), is not (!=), goes below (<), above (>),
//	                       down to (<=) or up to (>=) a value
//	stop NAME changes      stop whenever its value changes
//	stop                   the conditions there are
//	stop -NAME | stop -    take one away, or all of them
//
// NAME is what view takes: a view there is, a symbol's name or an address, and it may be
// followed by a type, "as NAME" and "in GROUP" as in view, so that one line shows a variable and
// puts a condition on it (stop 5C78 u16 >= 1000). VALUE is a number in the base the variable is
// shown in (or with $, 0x, # or % to say the base), or for a variable that is text, the text.
// OP can also be written as a word: eq, ne, lt, gt, le, ge.

// execStop is stop.
func execStop(e *debug.Engine, args []string) (string, error) {
	if len(args) == 0 {
		return listStops(e), nil
	}
	if args[0] == "-" && len(args) == 1 {
		return fmt.Sprintf(" %d stop(s) removed", e.ClearStops()), nil
	}
	if strings.HasPrefix(args[0], "-") && len(args) == 1 {
		name := args[0][1:]
		if _, v := e.FindView(name); v != nil && v.Stop.Armed() {
			e.SetStop(name, debug.StopCond{})
			return fmt.Sprintf(" %s no longer stops", v.Name), nil
		}
		return "", fmt.Errorf("stop: %q has no stop", name)
	}

	// The operator divides the line: what is before it is the variable, as view takes it,
	// and what is after it is the value.
	at, op := -1, debug.StopNever
	for i := 1; i < len(args); i++ {
		if o, ok := debug.ParseStopOp(args[i]); ok {
			at, op = i, o
			break
		}
	}
	if at < 0 {
		return "", fmt.Errorf("stop: want NAME OP VALUE, where OP is == != < > <= >= or changes")
	}
	value := args[at+1:]
	if op == debug.StopChanges && len(value) > 0 {
		return "", fmt.Errorf("stop: changes takes no value")
	}
	if op != debug.StopChanges && len(value) == 0 {
		return "", fmt.Errorf("stop: %s what?", args[at])
	}

	// Read the view and the condition whole before changing anything, so a refused line leaves
	// nothing behind -- no view half-made, no condition on a view that was already there.
	v, group, replaces, err := readView(e, args[:at])
	if err != nil {
		return "", fmt.Errorf("stop: %v", strings.TrimPrefix(err.Error(), "view: "))
	}
	cond := debug.StopCond{Op: op}
	switch {
	case op == debug.StopChanges:
	case v.IsText():
		if op != debug.StopEq && op != debug.StopNe {
			return "", fmt.Errorf("stop: text is compared with == or !=, or stops when it changes")
		}
		cond.Text = strings.Trim(strings.Join(value, " "), `"`)
	case len(value) != 1:
		return "", fmt.Errorf("stop: %q is not one number", strings.Join(value, " "))
	default:
		cond.Value, err = v.ParseNumber(value[0])
		if err != nil {
			return "", fmt.Errorf("stop: %v", err)
		}
	}
	// Everything parsed: now commit the view and arm the condition on it.
	stored := commitView(e, v, group, replaces)
	e.SetStop(stored.Name, cond)
	_, armed := e.FindView(stored.Name)
	return fmt.Sprintf(" stop: %s %s (it is %s)", armed.Name, armed.StopString(), e.FormatView(*armed)), nil
}

// listStops is every condition, one a line.
func listStops(e *debug.Engine) string {
	if e.StopCount() == 0 {
		return " no stops (stop NAME OP VALUE; OP is == != < > <= >= or changes)"
	}
	lines := []string{fmt.Sprintf(" %d stop(s):", e.StopCount())}
	for _, g := range e.ViewGroups() {
		for _, v := range g.Views {
			if v.Stop.Armed() {
				lines = append(lines, fmt.Sprintf("  %-12s %-22s it is %s", v.Name, v.StopString(), e.FormatView(v)))
			}
		}
	}
	return strings.Join(lines, "\n")
}

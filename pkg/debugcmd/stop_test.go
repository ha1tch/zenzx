// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debugcmd

import (
	"strings"
	"testing"

	"github.com/ha1tch/zenzx/pkg/debug"
)

// stop puts a condition on a variable: one there is, or one the same line makes, by name or by
// address and with a type; lists the conditions; and takes them away. The value is read in the
// base the variable is shown in. A line that is refused leaves nothing behind.
func TestStopSetsListsAndRemovesConditions(t *testing.T) {
	e, _, path := symEngine(t)
	if out := run(t, e, "stop"); !strings.Contains(out, "no stops") {
		t.Errorf("stop with none: %q", out)
	}
	run(t, e, "sym "+path)
	run(t, e, "view score u16")

	if out := run(t, e, "stop score >= 5000"); !strings.Contains(out, "score >= 5000") || !strings.Contains(out, "it is 4660") {
		t.Errorf("stop score >= 5000: %q", out)
	}
	if _, v := e.FindView("score"); v.Stop.Cond.Op != debug.StopGe || v.Stop.Cond.Value != 5000 {
		t.Errorf("the condition is %+v", v.Stop)
	}
	// a variable made by the line itself, with its type, name and group
	if out := run(t, e, "stop 9004 u8 hex as men in Player == 1F"); !strings.Contains(out, "men == $1F") {
		t.Errorf("stop of a new variable: %q", out)
	}
	if g, v := e.FindView("men"); v == nil || g.Name != "Player" || v.Addr != 0x9004 || v.Stop.Cond.Value != 0x1F || v.Base != debug.BaseHex {
		t.Fatal("the line did not make the variable men in Player with its condition")
	}
	// by a symbol's name, with no view of it yet
	if out := run(t, e, "stop lives changes"); !strings.Contains(out, "lives changes") {
		t.Errorf("stop lives changes: %q", out)
	}
	// text
	run(t, e, "view 9020 asciiz as title")
	if out := run(t, e, `stop title == "GAME OVER"`); !strings.Contains(out, `title == "GAME OVER"`) {
		t.Errorf("stop on text: %q", out)
	}
	if _, v := e.FindView("title"); v.Stop.Cond.Text != "GAME OVER" {
		t.Errorf("the text compared with is %q", v.Stop.Cond.Text)
	}
	// the operators as words
	for word, op := range map[string]debug.StopOp{"eq": debug.StopEq, "ne": debug.StopNe, "lt": debug.StopLt, "gt": debug.StopGt, "le": debug.StopLe, "ge": debug.StopGe} {
		run(t, e, "stop score "+word+" 7")
		if _, v := e.FindView("score"); v.Stop.Cond.Op != op || v.Stop.Cond.Value != 7 {
			t.Errorf("stop score %s 7 gave %+v", word, v.Stop)
		}
	}
	// prefixes say the base whatever the view's
	run(t, e, "stop score == $1234")
	if _, v := e.FindView("score"); v.Stop.Cond.Value != 0x1234 || v.StopString() != "== 4660" {
		t.Errorf("after == $1234 on a decimal view: %+v, written %q", v.Stop, v.StopString())
	}

	list := run(t, e, "stop")
	for _, piece := range []string{"4 stop(s)", "score", "== 4660", "men", "== $1F", "lives", "changes", "title", `== "GAME OVER"`} {
		if !strings.Contains(list, piece) {
			t.Errorf("the list has no %q:\n%s", piece, list)
		}
	}
	if out := run(t, e, "view"); !strings.Contains(out, "(stops when it == 4660)") {
		t.Errorf("view does not say which variables stop:\n%s", out)
	}

	// a change of type through view keeps the condition
	run(t, e, "view score hex")
	if _, v := e.FindView("score"); !v.Stop.Armed() || v.StopString() != "== $1234" {
		t.Errorf("after a change of base the condition is written %q", v.StopString())
	}

	// refused lines, and what they leave
	views := e.ViewCount()
	for _, bad := range []string{
		"stop score", "stop score ==", "stop score == 1 2", "stop score == ten", "stop score changes 3",
		"stop score == 70000", `stop title > "A"`, "stop 9100 u8 == 300", "stop nothing == 1", "stop -nothing",
	} {
		if err := runErr(e, bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if e.ViewCount() != views || e.StopCount() != 4 {
		t.Errorf("refused lines left %d views (were %d) and %d stops", e.ViewCount(), views, e.StopCount())
	}
	if _, v := e.FindView("score"); v.StopString() != "== $1234" || v.Kind != debug.ViewWord {
		t.Errorf("a refused line changed score: %s, %q", v.TypeString(), v.StopString())
	}

	if out := run(t, e, "stop -men"); !strings.Contains(out, "no longer stops") || e.StopCount() != 3 {
		t.Errorf("stop -men: %q, %d left", out, e.StopCount())
	}
	if _, v := e.FindView("men"); v == nil {
		t.Error("removing a stop removed the variable")
	}
	if out := run(t, e, "stop -"); !strings.Contains(out, "3 stop(s) removed") || e.StopCount() != 0 || e.ViewCount() != views {
		t.Errorf("stop -: %q; %d stops, %d views", out, e.StopCount(), e.ViewCount())
	}
}

// A run from the command line stops for a condition and says so, with the registers after it as
// after any stop.
func TestRunReportsAStopCondition(t *testing.T) {
	e, m, _ := symEngine(t)
	m.mem[0x9004] = 3
	run(t, e, "view 9004 as lives")
	run(t, e, "stop lives == 0")
	// flatMachine executes nothing, so the condition is brought about by hand between two polls,
	// which is what a surface whose machine runs by itself sees
	m.mem[0x9004] = 0
	s, ok := e.PollStops()
	if !ok {
		t.Fatal("the poll did not report the condition")
	}
	if got := debug.StopString(s); got != "lives == 0, it is 0 (while running)" {
		t.Errorf("the stop is written %q", got)
	}
	if out := run(t, e, "info"); !strings.Contains(out, "last=lives == 0") {
		t.Errorf("info does not have the stop as the last: %q", out)
	}
	help := run(t, e, "help")
	if !strings.Contains(help, "stop NAME OP VALUE") {
		t.Error("the help has no stop")
	}
}

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debug

import (
	"fmt"
	"strconv"
	"strings"
)

// Stops: a view (views.go) can carry a condition, and a run stops when the condition comes
// true: when a variable reaches a value, passes one, or changes. It is what an IDE calls a data
// breakpoint with a condition. The condition is on the variable as its type reads it, so a
// 16-bit score is compared as 16 bits and a name as text.
//
// A condition stops a run when it becomes true, not for as long as it stays true: a run started
// while it already holds goes on, and stops the next time it comes true after having been false.
// (Otherwise a run could never leave the place it stopped at.) "changes" has no false to come
// back from, and stops whenever the value is not what it was a moment before.
//
// Two things check the conditions. A run of the engine (Run, RunTo, StepN) checks after every
// instruction, so it stops at the instruction that made the condition true and can say which.
// A surface whose machine runs by itself, with no debugger driving it, asks PollStops when it
// likes (the window does, once a frame) and learns of the stop then, a frame's worth of
// instructions late at the most.

// StopOp is how a view's value is compared with the condition's.
type StopOp int

const (
	StopNever   StopOp = iota // no condition
	StopEq                    // ==
	StopNe                    // !=
	StopLt                    // <
	StopGt                    // >
	StopLe                    // <=
	StopGe                    // >=
	StopChanges               // the value is not what it was
)

// StopCond is the comparison itself: an operator and what it compares against (Value for a
// number, Text for text). It carries no state.
type StopCond struct {
	Op    StopOp
	Value uint32
	Text  string
}

// Armed says whether there is a comparison.
func (c StopCond) Armed() bool { return c.Op != StopNever }

// Condition is a StopCond plus the state the two triggers need: whether the comparison held at
// the last test (for the edge), and the reading at the last test (for StopChanges). The view the
// condition is on is passed to each method, so one Condition type serves a View the engine keeps
// and a (View, Condition) pair the scheduler holds for one wait-mem.
type Condition struct {
	Cond StopCond
	was  bool   // whether Cond held at the last Fired/Seed
	last string // the reading at the last Fired/Seed, for StopChanges
}

// Armed says whether there is a comparison.
func (c Condition) Armed() bool { return c.Cond.Armed() }

// Seed starts the condition from the memory as it is now, so the first Fired after it has a
// baseline. Called when a condition is armed and at the start of each run.
func (c *Condition) Seed(v View, read func(addr uint16, n int) []byte) {
	c.was = v.holds(c.Cond, read)
	c.last = v.reading(read)
}

// Holds is the level test: does the comparison hold of the memory as it is now? (expect-mem,
// wait-mem.) StopChanges never simply holds -- it is a matter of two readings -- so Holds is
// false for it; use Fired.
func (c *Condition) Holds(v View, read func(addr uint16, n int) []byte) bool {
	if c.Cond.Op == StopChanges {
		return false
	}
	return v.holds(c.Cond, read)
}

// Fired is the edge test: has the comparison come true since the last Fired/Seed? For a value
// condition that is "holds now and did not before"; for StopChanges it is "the reading differs
// from the last". Either way the state is brought up to date, so the next Fired compares against
// now.
func (c *Condition) Fired(v View, read func(addr uint16, n int) []byte) bool {
	if c.Cond.Op == StopChanges {
		now := v.reading(read)
		fired := now != c.last
		c.last = now
		return fired
	}
	now := v.holds(c.Cond, read)
	fired := now && !c.was
	c.was = now
	return fired
}

// ParseStopOp reads an operator as the stop command spells it: the signs, or the words eq, ne,
// lt, gt, le and ge for them, which every keyboard and every font has.
func ParseStopOp(word string) (StopOp, bool) {
	switch strings.ToLower(word) {
	case "==", "=", "eq":
		return StopEq, true
	case "!=", "<>", "ne":
		return StopNe, true
	case "<", "lt":
		return StopLt, true
	case ">", "gt":
		return StopGt, true
	case "<=", "le":
		return StopLe, true
	case ">=", "ge":
		return StopGe, true
	case "changes", "changed", "change":
		return StopChanges, true
	}
	return StopNever, false
}

func (op StopOp) String() string {
	return [...]string{"", "==", "!=", "<", ">", "<=", ">=", "changes"}[op]
}

// Number is the view's value as a number: its bytes, low byte first, or for a view in BCD the
// decimal number its digits spell. ok is false for text, and for BCD with a nibble that is no
// digit.
func (v View) Number(read func(addr uint16, n int) []byte) (n uint32, ok bool) {
	if v.IsText() {
		return 0, false
	}
	b := read(v.Addr, v.Size())
	if v.Base != BaseBCD {
		for i := len(b) - 1; i >= 0; i-- {
			n = n<<8 | uint32(b[i])
		}
		return n, true
	}
	for i := len(b) - 1; i >= 0; i-- {
		hi, lo := uint32(b[i]>>4), uint32(b[i]&0x0F)
		if hi > 9 || lo > 9 {
			return 0, false
		}
		n = n*100 + hi*10 + lo
	}
	return n, true
}

// FormatNumber writes a number as the view writes its own value: in its base and at its width.
func (v View) FormatNumber(n uint32) string {
	size := max(v.Size(), 1)
	switch v.Base {
	case BaseHex:
		return fmt.Sprintf("$%0*X", 2*size, n)
	case BaseBin:
		return "%" + fmt.Sprintf("%0*b", 8*size, n)
	case BaseBCD:
		return fmt.Sprintf("%0*d", 2*size, n)
	}
	return strconv.FormatUint(uint64(n), 10)
}

// ParseNumber reads a number someone typed to compare the view with. A prefix says the base
// whatever the view's is: $ or 0x for hexadecimal, # for decimal, % for binary. With none it is
// read in the base the view shows its value in, so that what is typed is what is seen: decimal
// for a decimal or BCD view, hexadecimal for a hexadecimal one, binary for a binary one.
func (v View) ParseNumber(s string) (uint32, error) {
	base := map[ViewBase]int{BaseDec: 10, BaseHex: 16, BaseBin: 2, BaseBCD: 10}[v.Base]
	digits := s
	switch {
	case strings.HasPrefix(s, "$"):
		base, digits = 16, s[1:]
	case strings.HasPrefix(s, "0x"), strings.HasPrefix(s, "0X"):
		base, digits = 16, s[2:]
	case strings.HasPrefix(s, "#"):
		base, digits = 10, s[1:]
	case strings.HasPrefix(s, "%"):
		base, digits = 2, s[1:]
	}
	n, err := strconv.ParseUint(digits, base, 32)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number in base %d", s, base)
	}
	if size := v.Size(); size > 0 && size < 4 && n >= 1<<(8*size) {
		return 0, fmt.Errorf("%s does not fit in %d bits", s, 8*size)
	}
	return uint32(n), nil
}

// StopString is the view's condition as it is written: "== 100", "changes", `== "GAME OVER"`.
// Empty when there is none.
func (v View) StopString() string {
	c := v.Stop.Cond
	switch {
	case !c.Armed():
		return ""
	case c.Op == StopChanges:
		return "changes"
	case v.IsText():
		return c.Op.String() + " " + quoteText([]byte(c.Text))
	}
	return c.Op.String() + " " + v.FormatNumber(c.Value)
}

// holds says whether the condition is true of the memory as it is. A "changes" is never simply
// true: it is a matter of two readings, which the engine keeps.
func (v View) holds(c StopCond, read func(addr uint16, n int) []byte) bool {
	if v.IsText() {
		text := v.text(read)
		switch c.Op {
		case StopEq:
			return text == c.Text
		case StopNe:
			return text != c.Text
		}
		return false
	}
	n, ok := v.Number(read)
	if !ok {
		return false
	}
	switch c.Op {
	case StopEq:
		return n == c.Value
	case StopNe:
		return n != c.Value
	case StopLt:
		return n < c.Value
	case StopGt:
		return n > c.Value
	case StopLe:
		return n <= c.Value
	case StopGe:
		return n >= c.Value
	}
	return false
}

// text is the view's text without the quotes Format puts round it.
func (v View) text(read func(addr uint16, n int) []byte) string {
	s := v.Format(read)
	s = strings.TrimSuffix(s, "...")
	return strings.TrimSuffix(strings.TrimPrefix(s, `"`), `"`)
}

// reading is the view's value as a comparable thing, for "changes": the bytes it reads.
func (v View) reading(read func(addr uint16, n int) []byte) string {
	if v.IsText() {
		return v.Format(read)
	}
	return string(read(v.Addr, v.Size()))
}

// StopCondition is a stop reason: a view's condition came true. Name and Cond are the view and
// its condition as written, Value the view's value at the stop, and PC the instruction that made
// it true when a run of the engine found it (HasPC), which a poll cannot know.
type StopCondition struct {
	Name, Cond, Value string
	PC                uint16
	HasPC             bool
}

func (StopCondition) stopReason() {}

// SetStop gives the view of a name a condition, or with a condition of StopNever takes it away.
// The condition starts from the memory as it is now. It reports whether there is such a view.
func (e *Engine) SetStop(name string, cond StopCond) bool {
	_, v := e.FindView(name)
	if v == nil {
		return false
	}
	v.Stop, v.Hit = Condition{Cond: cond}, false
	e.seedStop(v)
	return true
}

// ClearStops takes every view's condition away, and reports how many there were.
func (e *Engine) ClearStops() int {
	n := 0
	for _, g := range e.views {
		for i := range g.Views {
			if g.Views[i].Stop.Armed() {
				n++
			}
			g.Views[i].Stop, g.Views[i].Hit = Condition{}, false
		}
	}
	return n
}

// StopCount is how many views have a condition.
func (e *Engine) StopCount() int {
	n := 0
	for _, g := range e.views {
		for _, v := range g.Views {
			if v.Stop.Armed() {
				n++
			}
		}
	}
	return n
}

func (e *Engine) seedStop(v *View) {
	if !v.Stop.Armed() {
		return
	}
	v.Stop.Seed(*v, e.Reader(v.page()))
}

// reseedStops starts every condition from the memory as it is, and forgets which one stopped
// the last run. Called at the start of each run of the engine, as reseedWatches is. It reports
// whether there is any condition at all, so that a run with none pays nothing for them.
func (e *Engine) reseedStops() bool {
	e.SyncSymbols() // a view made from a symbol follows a table change before the run reads it
	any := false
	for _, g := range e.views {
		for i := range g.Views {
			v := &g.Views[i]
			v.Hit = false
			if v.Stop.Armed() {
				e.seedStop(v)
				any = true
			}
		}
	}
	return any
}

// checkStops tests every condition against the memory as it is now, and returns the first that
// has come true since the last test (every one is brought up to date). The view is marked as
// the one that stopped the run.
func (e *Engine) checkStops() (StopCondition, bool) {
	var hit StopCondition
	found := false
	for _, g := range e.views {
		for i := range g.Views {
			v := &g.Views[i]
			if !v.Stop.Armed() {
				continue
			}
			fired := v.Stop.Fired(*v, e.Reader(v.page()))
			if fired && !found {
				v.Hit = true
				hit = StopCondition{Name: v.Name, Cond: v.StopString(), Value: v.Format(e.Reader(v.page()))}
				found = true
			}
		}
	}
	return hit, found
}

// PollStops is for a surface whose machine runs by itself: it tests the conditions against the
// memory as it is now and reports one that has come true since the last test or poll. The stop
// is the surface's to make; the engine only says so, and records it as the last stop.
func (e *Engine) PollStops() (StopCondition, bool) {
	e.SyncSymbols()
	hit, ok := e.checkStops()
	if ok {
		e.lastStop = hit
	}
	return hit, ok
}

// ClearHits forgets which view stopped the last run. A surface that lets the machine run by
// itself again calls it, as a run of the engine does for itself.
func (e *Engine) ClearHits() {
	for _, g := range e.views {
		for i := range g.Views {
			g.Views[i].Hit = false
		}
	}
}

// stopAfter is what a run of the engine asks after each instruction, when there are conditions:
// whether one has come true. pc is the instruction that just ran, which is the one that made it
// so. The stop is recorded as the last.
func (e *Engine) stopAfter(pc uint16) (StopReason, bool) {
	hit, ok := e.checkStops()
	if !ok {
		return nil, false
	}
	hit.PC, hit.HasPC = pc, true
	e.lastStop = hit
	return hit, true
}

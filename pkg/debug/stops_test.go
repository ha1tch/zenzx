// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debug

import (
	"testing"
)

// countingProgram writes 1, 2, 3, 3 and 4 to 0x9000, one after another, and halts. The write of
// the i-th value is the instruction at 0x8002+5*i.
func countingProgram() (*Engine, *fakeMachine) {
	var prog []byte
	for _, n := range []byte{1, 2, 3, 3, 4} {
		prog = append(prog, 0x3E, n, 0x32, 0x00, 0x90) // LD A,n ; LD (0x9000),A
	}
	prog = append(prog, 0x76) // HALT
	e, m := newEngineWith(prog, 0x8000)
	e.SetView("", View{Name: "count", Addr: 0x9000})
	return e, m
}

// A run stops when a view's condition comes true, at the instruction that made it so, and says
// which; the view is marked. A run started while the condition holds goes on, and it does not
// stop again for a value that stays what it was.
func TestRunStopsWhenAVariableReachesAValue(t *testing.T) {
	e, m := countingProgram()
	if !e.SetStop("count", StopCond{Op: StopEq, Value: 3}) || e.StopCount() != 1 {
		t.Fatal("the condition was not set")
	}
	s, ok := e.Run().(StopCondition)
	if !ok {
		t.Fatalf("the run stopped for %v", StopString(e.LastStop()))
	}
	if s.Name != "count" || s.Cond != "== 3" || s.Value != "3" || !s.HasPC || s.PC != 0x800C {
		t.Errorf("the stop is %+v, want count == 3 by the write at 800C", s)
	}
	if m.mem[0x9000] != 3 || m.pc != 0x800F {
		t.Errorf("stopped with %d in the variable and the PC at %04X", m.mem[0x9000], m.pc)
	}
	if _, v := e.FindView("count"); !v.Hit {
		t.Error("the view is not marked as what stopped the run")
	}
	if got := StopString(s); got != "count == 3, it is 3 (by PC 800C)" {
		t.Errorf("the stop is written %q", got)
	}

	// On from there: 3 is written again, which is no news, then 4, and the program halts.
	if _, halted := e.Run().(StopHalted); !halted {
		t.Errorf("the second run stopped for %s", StopString(e.LastStop()))
	}
	if _, v := e.FindView("count"); v.Hit {
		t.Error("the mark outlived the run it was for")
	}
}

// Each operator stops at the first value that makes it true after having been false.
func TestEachStopOperator(t *testing.T) {
	for _, c := range []struct {
		op    StopOp
		value uint32
		at    byte // the value the variable has when the run stops; 0 for a run that halts
	}{
		{StopEq, 2, 2}, {StopEq, 4, 4}, {StopEq, 9, 0},
		{StopNe, 0, 1}, // it starts at 0: not different yet; 1 is
		{StopGt, 1, 2}, {StopGt, 3, 4}, {StopGt, 4, 0},
		{StopGe, 3, 3}, {StopGe, 5, 0},
		{StopLt, 1, 0}, // 0 < 1 from the start, and never stops being so until 1; it does not come true again
		{StopLe, 0, 0},
	} {
		e, m := countingProgram()
		e.SetStop("count", StopCond{Op: c.op, Value: c.value})
		r := e.Run()
		if c.at == 0 {
			if _, halted := r.(StopHalted); !halted {
				t.Errorf("count %s %d: stopped for %s with %d, want the halt", c.op, c.value, StopString(r), m.mem[0x9000])
			}
			continue
		}
		if _, hit := r.(StopCondition); !hit || m.mem[0x9000] != c.at {
			t.Errorf("count %s %d: stopped for %s with %d, want the condition at %d", c.op, c.value, StopString(r), m.mem[0x9000], c.at)
		}
	}
}

// "changes" stops at every write of another value, and not at a write of the same one.
func TestStopWhenAVariableChanges(t *testing.T) {
	e, m := countingProgram()
	e.SetStop("count", StopCond{Op: StopChanges})
	var seen []byte
	for i := 0; i < 10; i++ {
		r := e.Run()
		if _, hit := r.(StopCondition); !hit {
			if _, halted := r.(StopHalted); !halted {
				t.Fatalf("stopped for %s", StopString(r))
			}
			break
		}
		seen = append(seen, m.mem[0x9000])
	}
	if string(seen) != "\x01\x02\x03\x04" {
		t.Errorf("stopped at the values %v, want 1 2 3 4", seen)
	}
	if _, v := e.FindView("count"); v.StopString() != "changes" {
		t.Errorf("the condition is written %q", v.StopString())
	}
}

// A single step and a counted step stop for a condition too, and with no conditions a run is as
// it always was.
func TestStepsStopForAConditionAndRunsWithoutOneDoNot(t *testing.T) {
	e, m := countingProgram()
	if _, halted := e.Run().(StopHalted); !halted || m.mem[0x9000] != 4 {
		t.Fatalf("with no condition the run stopped for %s", StopString(e.LastStop()))
	}

	e, m = countingProgram()
	e.SetStop("count", StopCond{Op: StopEq, Value: 2})
	if s, hit := e.StepN(50).(StopCondition); !hit || s.PC != 0x8007 || m.mem[0x9000] != 2 {
		t.Errorf("step 50 stopped for %s", StopString(e.LastStop()))
	}
	e, _ = countingProgram()
	e.SetStop("count", StopCond{Op: StopEq, Value: 1})
	e.Step() // LD A,1
	if s, hit := e.Step().(StopCondition); !hit || s.PC != 0x8002 {
		t.Errorf("the step that wrote 1 stopped for %s", StopString(e.LastStop()))
	}
	e, _ = countingProgram()
	e.SetStop("count", StopCond{Op: StopEq, Value: 2})
	if s, hit := e.RunTo(0x8019).(StopCondition); !hit || s.PC != 0x8007 {
		t.Errorf("run to the end stopped for %s", StopString(e.LastStop()))
	}

	// taken away, it stops nothing
	e, _ = countingProgram()
	e.SetStop("count", StopCond{Op: StopEq, Value: 2})
	e.SetStop("count", StopCond{})
	if _, halted := e.Run().(StopHalted); !halted || e.StopCount() != 0 {
		t.Errorf("with its condition taken away the run stopped for %s", StopString(e.LastStop()))
	}
	if e.SetStop("nothing", StopCond{Op: StopEq}) {
		t.Error("a condition was set on a view that is not there")
	}
}

// A machine that runs by itself is polled: the poll reports a condition once when it has come
// true, not again while it stays true, and again when it comes true anew.
func TestPollStopsForAMachineThatRunsByItself(t *testing.T) {
	e, m := newEngineWith(nil, 0)
	e.SetView("", View{Name: "lives", Addr: 0x9004})
	m.mem[0x9004] = 3
	e.SetStop("lives", StopCond{Op: StopEq, Value: 0})
	if _, ok := e.PollStops(); ok {
		t.Fatal("a poll reported a condition that is not true")
	}
	m.mem[0x9004] = 2
	if _, ok := e.PollStops(); ok {
		t.Error("lives == 0 was reported at 2")
	}
	m.mem[0x9004] = 0
	s, ok := e.PollStops()
	if !ok || s.Name != "lives" || s.HasPC || StopString(s) != "lives == 0, it is 0 (while running)" {
		t.Errorf("at 0 the poll gave %+v (%v): %q", s, ok, StopString(s))
	}
	if _, v := e.FindView("lives"); !v.Hit {
		t.Error("the view is not marked")
	}
	if e.LastStop() != StopReason(s) {
		t.Error("the poll's stop is not the engine's last")
	}
	if _, ok := e.PollStops(); ok {
		t.Error("the poll reported it a second time while nothing changed")
	}
	e.ClearHits()
	if _, v := e.FindView("lives"); v.Hit {
		t.Error("the mark was not cleared")
	}
	m.mem[0x9004] = 3
	e.PollStops()
	m.mem[0x9004] = 0
	if _, ok := e.PollStops(); !ok {
		t.Error("come true anew, it was not reported")
	}
	// a condition set while it already holds waits for it to come true again
	e.SetStop("lives", StopCond{Op: StopEq, Value: 0})
	if _, ok := e.PollStops(); ok {
		t.Error("a condition that held when it was set was reported at once")
	}
	if n := e.ClearStops(); n != 1 || e.StopCount() != 0 {
		t.Errorf("clearing removed %d", n)
	}
}

// A view is compared as its type reads it: 16 and 32 bits whole, BCD as the number its digits
// spell, and text as text.
func TestStopsCompareAsTheViewsType(t *testing.T) {
	e, m := newEngineWith(nil, 0)
	read := m.ReadMem
	m.load(0x9000, []byte{0xE8, 0x03, 0x01, 0x00}) // 1000, and 66536 as 32 bits
	m.load(0x9010, []byte{0x50, 0x12})             // BCD 1250
	m.load(0x9020, []byte("GAME OVER\x00"))

	for _, c := range []struct {
		v    View
		cond StopCond
		want bool
	}{
		{View{Addr: 0x9000, Kind: ViewWord}, StopCond{Op: StopEq, Value: 1000}, true},
		{View{Addr: 0x9000, Kind: ViewByte}, StopCond{Op: StopEq, Value: 1000}, false},
		{View{Addr: 0x9000, Kind: ViewLong}, StopCond{Op: StopGt, Value: 65535}, true},
		{View{Addr: 0x9000, Kind: ViewWord}, StopCond{Op: StopGe, Value: 1001}, false},
		{View{Addr: 0x9010, Kind: ViewWord, Base: BaseBCD}, StopCond{Op: StopEq, Value: 1250}, true},
		{View{Addr: 0x9010, Kind: ViewWord, Base: BaseBCD}, StopCond{Op: StopGe, Value: 1251}, false},
		{View{Addr: 0x9010, Kind: ViewWord, Base: BaseDec}, StopCond{Op: StopEq, Value: 0x1250}, true},
		{View{Addr: 0x9020, Kind: ViewStringZ}, StopCond{Op: StopEq, Text: "GAME OVER"}, true},
		{View{Addr: 0x9020, Kind: ViewStringZ}, StopCond{Op: StopNe, Text: "GAME OVER"}, false},
		{View{Addr: 0x9020, Kind: ViewChars, Len: 4}, StopCond{Op: StopEq, Text: "GAME"}, true},
		{View{Addr: 0x9020, Kind: ViewStringZ}, StopCond{Op: StopGt, Text: "A"}, false}, // text has no order here
	} {
		c.v.Stop = Condition{Cond: c.cond}
		if got := c.v.holds(c.cond, read); got != c.want {
			t.Errorf("%s at %04X %s: %v, want %v", c.v.TypeString(), c.v.Addr, c.v.StopString(), got, c.want)
		}
	}
	m.mem[0x9010] = 0x5A // no BCD digit: the view is no number, and no condition on it holds
	badCond := StopCond{Op: StopNe, Value: 0}
	bad := View{Addr: 0x9010, Kind: ViewWord, Base: BaseBCD, Stop: Condition{Cond: badCond}}
	if _, ok := bad.Number(read); ok || bad.holds(badCond, read) {
		t.Error("a BCD view with a nibble that is no digit was compared")
	}

	// what is typed is read in the base the view shows, unless a prefix says otherwise
	for _, c := range []struct {
		v    View
		s    string
		want uint32
		ok   bool
	}{
		{View{Kind: ViewWord, Base: BaseDec}, "100", 100, true},
		{View{Kind: ViewWord, Base: BaseHex}, "100", 0x100, true},
		{View{Kind: ViewWord, Base: BaseBin}, "100", 4, true},
		{View{Kind: ViewWord, Base: BaseBCD}, "100", 100, true},
		{View{Kind: ViewWord, Base: BaseDec}, "$FF", 255, true},
		{View{Kind: ViewWord, Base: BaseHex}, "#255", 255, true},
		{View{Kind: ViewWord, Base: BaseDec}, "0x10", 16, true},
		{View{Kind: ViewByte, Base: BaseDec}, "%1010", 10, true},
		{View{Kind: ViewByte, Base: BaseDec}, "256", 0, false},
		{View{Kind: ViewWord, Base: BaseDec}, "65536", 0, false},
		{View{Kind: ViewLong, Base: BaseDec}, "4000000000", 4000000000, true},
		{View{Kind: ViewWord, Base: BaseDec}, "ten", 0, false},
		{View{Kind: ViewWord, Base: BaseBin}, "102", 0, false},
	} {
		got, err := c.v.ParseNumber(c.s)
		if (err == nil) != c.ok || (c.ok && got != c.want) {
			t.Errorf("%q for a %s view: %d (%v), want %d (ok %v)", c.s, c.v.TypeString(), got, err, c.want, c.ok)
		}
	}
	// and a condition is written in the view's base
	for _, c := range []struct {
		v    View
		want string
	}{
		{View{Kind: ViewWord, Base: BaseHex, Stop: Condition{Cond: StopCond{Op: StopGe, Value: 0x1F}}}, ">= $001F"},
		{View{Kind: ViewByte, Base: BaseBin, Stop: Condition{Cond: StopCond{Op: StopEq, Value: 5}}}, "== %00000101"},
		{View{Kind: ViewWord, Base: BaseBCD, Stop: Condition{Cond: StopCond{Op: StopLt, Value: 50}}}, "< 0050"},
		{View{Kind: ViewStringZ, Stop: Condition{Cond: StopCond{Op: StopEq, Text: "HI"}}}, `== "HI"`},
		{View{Kind: ViewWord}, ""},
	} {
		if got := c.v.StopString(); got != c.want {
			t.Errorf("a %s condition is written %q, want %q", c.v.TypeString(), got, c.want)
		}
	}
	_ = e
}

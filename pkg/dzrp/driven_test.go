// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp_test

import (
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ha1tch/zenzx/pkg/debug"
	"github.com/ha1tch/zenzx/pkg/dzrp"
	"github.com/ha1tch/zenzx/pkg/dzrp/dzrptest"
)

// drivenMachine is an exec machine that runs its own frames (FrameRunner) and is told when the
// session's loop drives it (DrivenMarker), as ZenZX's adapter is.
type drivenMachine struct {
	*execMachine
	driven atomic.Bool
	frames atomic.Int64
}

func (m *drivenMachine) RunDebugFrame() (debug.StopReason, bool) {
	m.frames.Add(1)
	time.Sleep(time.Millisecond) // a frame takes time, so the loop is still running when the client goes
	return m.eng.RunFrame(m.frameCycles)
}

func (m *drivenMachine) SetDebugDriven(on bool) { m.driven.Store(on) }

// A CONTINUE marks the machine driven while its loop runs, and the loop ends with the session:
// a client that goes away mid-CONTINUE leaves no goroutine running the machine, and the machine
// is no longer marked driven, so the front end's own loop takes it back. Before this a
// disconnected client's loop ran on for ever beside the window's, two runners on one CPU.
func TestContinueLoopEndsWithTheSessionAndUnmarksTheMachine(t *testing.T) {
	// 0x8000: JP 0x8000 -- runs for ever, nothing stops it
	m := &drivenMachine{execMachine: newExecMachine([]byte{0xC3, 0x00, 0x80}, 0x8000)}
	a, b := net.Pipe()
	errc := make(chan error, 1)
	go func() { errc <- dzrp.NewSession(a, m, nil, true).Serve() }()
	t.Cleanup(func() { a.Close() })
	c := dzrptest.New(b)
	if _, err := c.Do(dzrp.CmdContinue, continuePayload(0, 0)); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for !m.driven.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !m.driven.Load() {
		t.Fatal("the machine was not marked driven while CONTINUE ran")
	}
	// The client goes away mid-run.
	b.Close()
	select {
	case <-errc:
	case <-time.After(3 * time.Second):
		t.Fatal("Serve did not return after the client closed: the continue loop held it, or ran on")
	}
	if m.driven.Load() {
		t.Error("the machine is still marked driven after the session ended")
	}
	n := m.frames.Load()
	time.Sleep(20 * time.Millisecond)
	if m.frames.Load() != n {
		t.Errorf("frames still being run after the session ended: %d then %d", n, m.frames.Load())
	}
}

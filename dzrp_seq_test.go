// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"testing"
	"time"

	"github.com/ha1tch/zenzx/pkg/dzrpclient"
)

// TestE2EContinuePauseThenCommands reproduces the DeZog sequence that showed "No response received
// from remote" after a manual break: continue, pause, then issue more commands (registers, memory).
// Every command after the pause must still get a response.
func TestE2EContinuePauseThenCommands(t *testing.T) {
	ports := twoMachineServer(t, false)
	c := dial(t, ports[0])
	if _, err := c.Init(2, 2, 0, "probe"); err != nil {
		t.Fatal(err)
	}
	// A tiny loop so there is something to run.
	if err := c.WriteMem(0x8000, []byte{0x00, 0xC3, 0x00, 0x80}); err != nil { // NOP; JP 0x8000
		t.Fatal(err)
	}
	if err := c.SetRegister(dzrpclient.RegPC, 0x8000); err != nil {
		t.Fatal(err)
	}
	if err := c.Continue(0, 0, dzrpclient.AltContinue); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if err := c.Pause(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.WaitPause(2 * time.Second); err != nil {
		t.Fatalf("no NTF_PAUSE after pause: %v", err)
	}
	// The commands DeZog issues after a break: registers, then memory at PC (its disassembly read).
	regs, err := c.GetRegisters()
	if err != nil {
		t.Fatalf("GET_REGISTERS after break: %v", err)
	}
	if _, err := c.ReadMem(regs.PC, 16); err != nil {
		t.Fatalf("READ_MEM after break (the disassembly read): %v", err)
	}
	// And a second continue/pause cycle, to be sure the session is still healthy.
	if err := c.Continue(0, 0, dzrpclient.AltContinue); err != nil {
		t.Fatalf("second continue: %v", err)
	}
	time.Sleep(150 * time.Millisecond)
	if err := c.Pause(); err != nil {
		t.Fatalf("second pause: %v", err)
	}
	if _, err := c.WaitPause(2 * time.Second); err != nil {
		t.Fatalf("no NTF_PAUSE after second pause: %v", err)
	}
}

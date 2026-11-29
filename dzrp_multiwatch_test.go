// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"testing"
	"time"

	"github.com/ha1tch/zenzx/pkg/dzrpclient"
)

// TestE2EConcurrentWatchesArePerMachine proves that two machines running at once under -multi,
// each with its own DZRP client, carry independent watchpoints: a watch set on machine 1 fires on
// machine 1's memory and never on machine 2's, and vice versa. This is the concurrency guarantee
// the engine-per-machine design has to keep -- a client watch is the machine's, not shared.
//
// Each machine runs a program that writes a sentinel to a DIFFERENT address and then loops:
//
//	machine 1:  LD A,0x11 ; LD (0x9000),A ; JP loop     -- watch is at 0x9000
//	machine 2:  LD A,0x22 ; LD (0xA000),A ; JP loop     -- watch is at 0xA000
//
// With client 1 watching 0x9000 and client 2 watching 0xA000, a CONTINUE on each stops on its own
// watch at its own address. Then the cross case: client 1 watching machine 1 at 0xA000 (which only
// machine 2 writes) never stops -- machine 1 does not touch 0xA000.
func TestE2EConcurrentWatchesArePerMachine(t *testing.T) {
	ports := twoMachineServer(t, false)

	c1 := dial(t, ports[0])
	c2 := dial(t, ports[1])
	if _, err := c1.Init(2, 2, 0, "go-dzrpclient"); err != nil {
		t.Fatal(err)
	}
	if _, err := c2.Init(2, 2, 0, "go-dzrpclient"); err != nil {
		t.Fatal(err)
	}

	// Program each machine: LD A,n ; LD (addr),A ; JP back-to-the-store (so it writes every loop).
	// 0x8000: 3E nn | 32 lo hi | C3 02 80  (JP 0x8002, the store, so the write repeats)
	prog := func(val byte, addr uint16) []byte {
		return []byte{0x3E, val, 0x32, byte(addr), byte(addr >> 8), 0xC3, 0x02, 0x80}
	}
	if err := c1.WriteMem(0x8000, prog(0x11, 0x9000)); err != nil {
		t.Fatal(err)
	}
	if err := c1.SetRegister(dzrpclient.RegPC, 0x8000); err != nil {
		t.Fatal(err)
	}
	if err := c2.WriteMem(0x8000, prog(0x22, 0xA000)); err != nil {
		t.Fatal(err)
	}
	if err := c2.SetRegister(dzrpclient.RegPC, 0x8000); err != nil {
		t.Fatal(err)
	}

	// Each client sets a write-watch on its OWN machine's address.
	if eb, err := c1.AddWatchpoint(0x9000, 1, dzrpclient.WatchWrite); err != nil || eb != 0 {
		t.Fatalf("c1 watch 0x9000: eb=%d err=%v", eb, err)
	}
	if eb, err := c2.AddWatchpoint(0xA000, 1, dzrpclient.WatchWrite); err != nil || eb != 0 {
		t.Fatalf("c2 watch 0xA000: eb=%d err=%v", eb, err)
	}

	// Run both concurrently.
	if err := c1.Continue(0, 0, dzrpclient.AltContinue); err != nil {
		t.Fatal(err)
	}
	if err := c2.Continue(0, 0, dzrpclient.AltContinue); err != nil {
		t.Fatal(err)
	}

	ev1, err := c1.WaitPause(3 * time.Second)
	if err != nil {
		t.Fatalf("machine 1 did not stop on its watch: %v", err)
	}
	ev2, err := c2.WaitPause(3 * time.Second)
	if err != nil {
		t.Fatalf("machine 2 did not stop on its watch: %v", err)
	}

	// Each stopped on a watch write, at its own address.
	if ev1.Reason != dzrpclient.BreakWatchWrite || ev1.Addr != 0x9000 {
		t.Errorf("machine 1 stop: reason=%d addr=0x%04X, want watch-write @9000", ev1.Reason, ev1.Addr)
	}
	if ev2.Reason != dzrpclient.BreakWatchWrite || ev2.Addr != 0xA000 {
		t.Errorf("machine 2 stop: reason=%d addr=0x%04X, want watch-write @A000", ev2.Reason, ev2.Addr)
	}

	// Confirm the memory each machine wrote is its own sentinel, independent.
	m1, _ := c1.ReadMem(0x9000, 1)
	m2, _ := c2.ReadMem(0xA000, 1)
	if len(m1) != 1 || m1[0] != 0x11 {
		t.Errorf("machine 1 @9000 = %X, want 11", m1)
	}
	if len(m2) != 1 || m2[0] != 0x22 {
		t.Errorf("machine 2 @A000 = %X, want 22", m2)
	}
	// And the cross-check: machine 1 never wrote 0xA000, machine 2 never wrote 0x9000.
	cross1, _ := c1.ReadMem(0xA000, 1)
	cross2, _ := c2.ReadMem(0x9000, 1)
	if len(cross1) == 1 && cross1[0] == 0x22 {
		t.Error("machine 1 somehow has machine 2's sentinel at 0xA000 -- machines are not isolated")
	}
	if len(cross2) == 1 && cross2[0] == 0x11 {
		t.Error("machine 2 somehow has machine 1's sentinel at 0x9000 -- machines are not isolated")
	}
}

// TestE2EWatchOnlyFiresForItsOwnMachine is the negative case: a watch on an address only the OTHER
// machine writes never stops this machine. Machine 1 watches 0xA000 (which only machine 2 writes);
// its CONTINUE runs without a watch stop, so WaitPause times out.
func TestE2EWatchOnlyFiresForItsOwnMachine(t *testing.T) {
	ports := twoMachineServer(t, false)
	c1 := dial(t, ports[0])
	if _, err := c1.Init(2, 2, 0, "go-dzrpclient"); err != nil {
		t.Fatal(err)
	}
	// Machine 1 writes 0x9000 only.
	prog := []byte{0x3E, 0x11, 0x32, 0x00, 0x90, 0xC3, 0x02, 0x80}
	if err := c1.WriteMem(0x8000, prog); err != nil {
		t.Fatal(err)
	}
	if err := c1.SetRegister(dzrpclient.RegPC, 0x8000); err != nil {
		t.Fatal(err)
	}
	// Watch 0xA000, which machine 1 never writes.
	if eb, err := c1.AddWatchpoint(0xA000, 1, dzrpclient.WatchWrite); err != nil || eb != 0 {
		t.Fatalf("watch: eb=%d err=%v", eb, err)
	}
	if err := c1.Continue(0, 0, dzrpclient.AltContinue); err != nil {
		t.Fatal(err)
	}
	// No write to 0xA000 happens, so no watch stop: WaitPause should time out. Keep it short.
	if ev, err := c1.WaitPause(1200 * time.Millisecond); err == nil {
		t.Errorf("machine 1 stopped on a watch it should never hit: reason=%d addr=0x%04X", ev.Reason, ev.Addr)
	}
	// Tidy: pause the running machine so the server goroutine ends cleanly.
	_ = c1.Pause()
	c1.WaitPause(time.Second)
}

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

//go:build !headless

package zenzx

import (
	"os"
	"testing"
)

// The deck's per-frame advance leaves a machine alone while a remote debugger holds it
// (-dzrp-break): its PC does not move across frames, while a machine that is not held runs.
func TestDeckRunBehindSkipsHeldMachine(t *testing.T) {
	held := NewZenZX(AudioBackendOto)
	free := NewZenZX(AudioBackendOto)
	// Both at 0x8000: NOP; JP 0x8000 -- a loop that moves PC every instruction.
	bin := t.TempDir() + "/loop.bin"
	if err := os.WriteFile(bin, []byte{0x00, 0xC3, 0x00, 0x80}, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, zx := range []*ZenZX{held, free} {
		if err := zx.LoadBIN(bin, 0x8000, 0x8000); err != nil {
			t.Fatal(err)
		}
	}
	d := &machineDeck{
		machines: []*deckMachine{{zx: NewZenZX(AudioBackendOto)}, {zx: held}, {zx: free}},
		front:    0,
		held:     func(zx *ZenZX) bool { return zx == held },
	}
	for f := 0; f < 3; f++ {
		d.runBehind(f, 30*50)
	}
	if pc := held.Engine().Regs().PC; pc != 0x8000 {
		t.Errorf("held machine's PC moved to 0x%04X; it must stay at 0x8000 across frames", pc)
	}
	// (Not R: this loop fetches a multiple of 128 times per three frames, so R wraps to 0.)
	if r := free.Engine().Regs(); r.Cycles == 0 {
		t.Error("the machine that is not held did not run")
	}
}

// Without the hook, no machine is held.
func TestDeckRunBehindWithoutHoldHook(t *testing.T) {
	d := &machineDeck{machines: []*deckMachine{{zx: NewZenZX(AudioBackendOto)}}}
	if d.isHeld(d.machines[0].zx) {
		t.Error("a deck without a held hook reported a machine held")
	}
}

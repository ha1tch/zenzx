// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0
//go:build headless

package zenzx

import (
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/ha1tch/zendis/pkg/disasm"
	"github.com/ha1tch/zenzx/pkg/dzrp"
	"github.com/ha1tch/zenzx/pkg/dzrpclient"
)

// TestDZRPBinLoadedAttachDisassembles is the real VS Code debugging scenario minus VS Code: the
// machine has a program loaded (as -bin demo.bin -binaddr 0x8000 -binstart 0x8000 would), then a
// client attaches and reads 0x8000. The code must be resident and disassemble to the real program.
//
// This is the regression guard for a misdiagnosed bug: earlier screenshots showed nop fill at
// 0x8000 under DeZog, which looked like a protocol or disassembly defect. It was neither. DeZog's
// cspect attach does not load the program -- it assumes the remote already has it. With nothing
// loaded, 0x8000 is empty RAM, and the transport read it faithfully (nop = 0x00). The fix is to
// make the program resident before the listener accepts, which ZenZX's existing -bin flags do; no
// new load path. With the bin loaded, attach sees PC at the entry and the real disassembly.
//
// The test also exercises wire logging (wirelog.go): the logged exchange is in the test output.
func TestDZRPBinLoadedAttachDisassembles(t *testing.T) {
	// demo.bin: LD HL,0x9000 / LD (HL),0x2A / INC L / JP 0x8003
	demo := []byte{0x21, 0x00, 0x90, 0x36, 0x2A, 0x2C, 0xC3, 0x03, 0x80}
	want := []string{"LD HL,0x9000", "LD (HL),0x2A", "INC L", "JP 0x8003"}

	binPath := t.TempDir() + "/demo.bin"
	if err := os.WriteFile(binPath, demo, 0o644); err != nil {
		t.Fatal(err)
	}

	m48 := NewZenZX(AudioBackendOto)
	// Load the program resident with PC at the entry, exactly as the -bin/-binaddr/-binstart flags
	// do, before any listener accepts -- the machine the debugger attaches to already has the code.
	if err := m48.LoadBIN(binPath, 0x8000, 0x8000); err != nil {
		t.Fatal(err)
	}

	dzrp.SetSessionLogger(func(format string, args ...any) { t.Logf(format, args...) })
	t.Cleanup(func() { dzrp.SetSessionLogger(nil) })
	ls, err := startDZRPListeners([]*ZenZX{m48}, "127.0.0.1", []int{0}, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, l := range ls {
			l.Close()
		}
	})
	_, portStr, _ := net.SplitHostPort(ls[0].Addr())
	port, _ := strconv.Atoi(portStr)

	c, err := dzrpclient.Dial(net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	if _, err := c.Init(2, 2, 0, "attach-probe"); err != nil {
		t.Fatal(err)
	}

	regs, err := c.GetRegisters()
	if err != nil {
		t.Fatal(err)
	}
	if regs.PC != 0x8000 {
		t.Errorf("PC after attach = 0x%04X, want 0x8000 (the -binstart entry)", regs.PC)
	}

	got, err := c.ReadMem(0x8000, uint16(len(demo)))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("bytes @0x8000 = % X", got)
	for i := range demo {
		if got[i] != demo[i] {
			t.Fatalf("0x%04X: got %02X want %02X -- the program is NOT resident (this was the screenshot bug)", 0x8000+i, got[i], demo[i])
		}
	}

	// It disassembles to the real program, instruction by instruction, not nop fill.
	var lines []string
	for off := 0; off < len(got); {
		ins, derr := disasm.DecodeTarget(got, off, uint16(0x8000+off), disasm.TargetZ80)
		if derr != nil {
			t.Fatalf("disasm at +%d: %v", off, derr)
		}
		text := ins.Mnemonic
		if ins.Operands != "" {
			text += " " + ins.Operands
		}
		lines = append(lines, text)
		t.Logf("%04X  %s", 0x8000+off, text)
		off += ins.Length
	}
	if len(lines) != len(want) {
		t.Fatalf("decoded %d instructions, want %d: %v", len(lines), len(want), lines)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Errorf("instruction %d = %q, want %q", i, lines[i], want[i])
		}
	}
}

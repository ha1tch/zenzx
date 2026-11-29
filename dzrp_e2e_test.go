// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/ha1tch/zenzx/pkg/dzrpclient"
)

// End-to-end: a real ZenZX, with a real DZRP listener on a real socket, driven by the independent
// Go DZRP client (pkg/dzrpclient, which shares no code with the server). This is the cross-check
// that the server speaks the protocol a DeZog-shaped client expects, short of running DeZog itself.

// twoMachineListeners starts two real machines (a 48K and a 128K) with DZRP listeners on free
// ports and returns the pool's ports. The listeners are closed on cleanup.
func twoMachineServer(t *testing.T, plain bool) (ports []int) {
	t.Helper()
	m48 := NewZenZX(AudioBackendOto)
	m128 := NewZenZX(AudioBackendOto)
	m128.is128K = true
	machines := []*ZenZX{m48, m128}
	ls, err := startDZRPListeners(machines, "127.0.0.1", []int{0, 0}, plain)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, l := range ls {
			l.Close()
		}
	})
	for _, l := range ls {
		_, portStr, err := net.SplitHostPort(l.Addr())
		if err != nil {
			t.Fatalf("parsing listener address %q: %v", l.Addr(), err)
		}
		p, _ := strconv.Atoi(portStr)
		ports = append(ports, p)
	}
	return ports
}

func dial(t *testing.T, port int) *dzrpclient.Client {
	t.Helper()
	c, err := dzrpclient.Dial(net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		t.Fatalf("dialing DZRP port %d: %v", port, err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

// The handshake and register read work over the socket against a real 48K.
func TestE2EHandshakeAndRegisters(t *testing.T) {
	ports := twoMachineServer(t, false)
	c := dial(t, ports[0])
	init, err := c.Init(2, 2, 0, "go-dzrpclient")
	if err != nil {
		t.Fatal(err)
	}
	if init.Error != 0 {
		t.Fatalf("INIT error byte %d", init.Error)
	}
	if init.MachineType != 2 { // ZX48K
		t.Errorf("machine type %d, want 2 (48K)", init.MachineType)
	}
	regs, err := c.GetRegisters()
	if err != nil {
		t.Fatal(err)
	}
	// A real 48K reports a sane SP and a two-slot layout (ROM + RAM).
	if len(regs.Slots) != 2 {
		t.Errorf("48K slot count %d, want 2", len(regs.Slots))
	}
}

// GET_SUPPORTED_COMMANDS advertises the DZENRP extension when it is on, and not when -dzrp-plain.
func TestE2ESupportedCommandsReflectsExtension(t *testing.T) {
	// Extension on.
	ports := twoMachineServer(t, false)
	c := dial(t, ports[0])
	if _, err := c.Init(2, 2, 0, "go-dzrpclient"); err != nil {
		t.Fatal(err)
	}
	cmds, err := c.SupportedCommands()
	if err != nil {
		t.Fatal(err)
	}
	if !cmds[dzrpclient.CmdGetMachines] {
		t.Error("extension on: CMD_GET_MACHINES should be advertised")
	}

	// Plain: a fresh server with -dzrp-plain.
	plainPorts := twoMachineServer(t, true)
	pc := dial(t, plainPorts[0])
	if _, err := pc.Init(2, 2, 0, "go-dzrpclient"); err != nil {
		t.Fatal(err)
	}
	pcmds, err := pc.SupportedCommands()
	if err != nil {
		t.Fatal(err)
	}
	if pcmds[dzrpclient.CmdGetMachines] {
		t.Error("plain mode: CMD_GET_MACHINES should NOT be advertised")
	}
}

// Memory and port writes round-trip through the real machine over the socket.
func TestE2EMemAndPortRoundTrip(t *testing.T) {
	ports := twoMachineServer(t, false)
	c := dial(t, ports[0])
	if _, err := c.Init(2, 2, 0, "go-dzrpclient"); err != nil {
		t.Fatal(err)
	}
	if err := c.WriteMem(0x8000, []byte{0xDE, 0xAD, 0xBE, 0xEF}); err != nil {
		t.Fatal(err)
	}
	got, err := c.ReadMem(0x8000, 4)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string([]byte{0xDE, 0xAD, 0xBE, 0xEF}) {
		t.Errorf("mem read back %X, want DEADBEEF", got)
	}
	if err := c.WritePort(0x7FFD, 0x10); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ReadPort(0x7FFD); err != nil {
		t.Fatal(err)
	}
}

// A breakpoint set over the socket stops a CONTINUE, and NTF_PAUSE reports it with reason
// breakpoint. The program is a two-instruction loop (JP to itself); a breakpoint on the JP is the
// only thing that stops it.
func TestE2EBreakpointAndContinue(t *testing.T) {
	ports := twoMachineServer(t, false)
	c := dial(t, ports[0])
	if _, err := c.Init(2, 2, 0, "go-dzrpclient"); err != nil {
		t.Fatal(err)
	}
	// NOP; JP 0x8000 at 0x8000, and PC set there.
	if err := c.WriteMem(0x8000, []byte{0x00, 0xC3, 0x00, 0x80}); err != nil {
		t.Fatal(err)
	}
	if err := c.SetRegister(dzrpclient.RegPC, 0x8000); err != nil {
		t.Fatal(err)
	}
	id, err := c.AddBreakpoint(0x8001, "")
	if err != nil {
		t.Fatal(err)
	}
	if id == 0 {
		t.Fatal("AddBreakpoint returned id 0")
	}
	if err := c.Continue(0, 0, dzrpclient.AltContinue); err != nil {
		t.Fatal(err)
	}
	ev, err := c.WaitPause(3 * time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Reason != dzrpclient.BreakBreakpoint {
		t.Errorf("stop reason %d, want %d (breakpoint)", ev.Reason, dzrpclient.BreakBreakpoint)
	}
	if ev.Addr != 0x8001 {
		t.Errorf("break address 0x%04X, want 0x8001", ev.Addr)
	}
}

// The DZENRP path: GET_MACHINES lists both machines over one socket, SELECT picks the 128K, and
// GET_MACHINE_INFO then reports it with a non-empty program name.
func TestE2EMachineSelectionAndInfo(t *testing.T) {
	ports := twoMachineServer(t, false)
	c := dial(t, ports[0]) // connect to machine 1's port; the extension sees both
	if _, err := c.Init(2, 2, 0, "go-dzrpclient"); err != nil {
		t.Fatal(err)
	}
	errByte, machines, err := c.GetMachines()
	if err != nil {
		t.Fatal(err)
	}
	if errByte != dzrpclient.ExtOK {
		t.Fatalf("GET_MACHINES error byte %d", errByte)
	}
	if len(machines) != 2 {
		t.Fatalf("GET_MACHINES listed %d machines, want 2", len(machines))
	}
	if machines[0].Type != 2 || machines[1].Type != 3 {
		t.Errorf("machine types %d,%d, want 2 (48K), 3 (128K)", machines[0].Type, machines[1].Type)
	}
	// Select machine 2 (the 128K) and read its info.
	sErr, mType, err := c.SelectMachine(2)
	if err != nil {
		t.Fatal(err)
	}
	if sErr != dzrpclient.ExtOK || mType != 3 {
		t.Fatalf("SELECT 2: err=%d type=%d, want ok and type 3", sErr, mType)
	}
	info, err := c.GetMachineInfo()
	if err != nil {
		t.Fatal(err)
	}
	if info.Error != dzrpclient.ExtOK {
		t.Fatalf("GET_MACHINE_INFO error byte %d", info.Error)
	}
	if info.ProgramName == "" {
		t.Error("GET_MACHINE_INFO returned an empty program name")
	}
	if info.CyclesPerFrame == 0 {
		t.Error("GET_MACHINE_INFO returned 0 cycles per frame")
	}
}

// READ_STATE then WRITE_STATE round-trips the whole machine over the socket: change PC, read a
// state, change PC again, write the state back, and PC is restored.
func TestE2EStateRoundTrip(t *testing.T) {
	ports := twoMachineServer(t, false)
	c := dial(t, ports[0])
	if _, err := c.Init(2, 2, 0, "go-dzrpclient"); err != nil {
		t.Fatal(err)
	}
	if err := c.SetRegister(dzrpclient.RegPC, 0x1234); err != nil {
		t.Fatal(err)
	}
	blob, err := c.ReadState()
	if err != nil {
		t.Fatal(err)
	}
	if len(blob) == 0 {
		t.Fatal("READ_STATE returned an empty blob")
	}
	if err := c.SetRegister(dzrpclient.RegPC, 0x9999); err != nil {
		t.Fatal(err)
	}
	if err := c.WriteState(blob); err != nil {
		t.Fatal(err)
	}
	regs, err := c.GetRegisters()
	if err != nil {
		t.Fatal(err)
	}
	if regs.PC != 0x1234 {
		t.Errorf("after WRITE_STATE, PC = 0x%04X, want 0x1234", regs.PC)
	}
}

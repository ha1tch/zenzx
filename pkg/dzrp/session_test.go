// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp_test

import (
	"net"
	"testing"

	"github.com/ha1tch/zenzx/pkg/debug"
	"github.com/ha1tch/zenzx/pkg/dzrp"
	"github.com/ha1tch/zenzx/pkg/dzrp/dzrptest"
)

// fakeMachine is a Machine test double: a fixed type and name for the handshake, plus backing
// state (registers, 64K RAM, ports, a snapshot slot) for the stage-2 engine commands. It is a
// pointer receiver where it mutates, so a test can inspect what a command changed.
type fakeMachine struct {
	typ  dzrp.MachineType
	name string

	regs  debug.Regs
	mem   [0x10000]byte
	ports map[uint16]uint8
	snap  []byte // last SnapshotBytes result, returned again by a round-trip test
}

func (m *fakeMachine) Type() dzrp.MachineType { return m.typ }
func (m *fakeMachine) ProgramName() string    { return m.name }

func (m *fakeMachine) Regs() debug.Regs { return m.regs }

// SetReg writes the named register into the backing snapshot, covering every name the DZRP
// register table drives. It mirrors the facade's own SetReg so the test exercises the same
// name set the real machine answers to.
func (m *fakeMachine) SetReg(name string, v uint16) bool {
	lo := uint8(v)
	hi := uint8(v >> 8)
	switch name {
	case "A":
		m.regs.A = lo
	case "F":
		m.regs.F = lo
	case "B":
		m.regs.B = lo
	case "C":
		m.regs.C = lo
	case "D":
		m.regs.D = lo
	case "E":
		m.regs.E = lo
	case "H":
		m.regs.H = lo
	case "L":
		m.regs.L = lo
	case "BC":
		m.regs.B, m.regs.C = hi, lo
	case "DE":
		m.regs.D, m.regs.E = hi, lo
	case "HL":
		m.regs.H, m.regs.L = hi, lo
	case "AF":
		m.regs.A, m.regs.F = hi, lo
	case "IX":
		m.regs.IXH, m.regs.IXL = hi, lo
	case "IY":
		m.regs.IYH, m.regs.IYL = hi, lo
	case "IXH":
		m.regs.IXH = lo
	case "IXL":
		m.regs.IXL = lo
	case "IYH":
		m.regs.IYH = lo
	case "IYL":
		m.regs.IYL = lo
	case "SP":
		m.regs.SP = v
	case "PC":
		m.regs.PC = v
	case "I":
		m.regs.I = lo
	case "R":
		m.regs.R = lo
	case "IM":
		m.regs.IM = lo
	case "A'":
		m.regs.Ap = lo
	case "F'":
		m.regs.Fp = lo
	case "B'":
		m.regs.Bp = lo
	case "C'":
		m.regs.Cp = lo
	case "D'":
		m.regs.Dp = lo
	case "E'":
		m.regs.Ep = lo
	case "H'":
		m.regs.Hp = lo
	case "L'":
		m.regs.Lp = lo
	case "AF'":
		m.regs.Ap, m.regs.Fp = hi, lo
	case "BC'":
		m.regs.Bp, m.regs.Cp = hi, lo
	case "DE'":
		m.regs.Dp, m.regs.Ep = hi, lo
	case "HL'":
		m.regs.Hp, m.regs.Lp = hi, lo
	default:
		return false
	}
	return true
}

func (m *fakeMachine) ReadMem(addr uint16, n int) []byte {
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		out[i] = m.mem[(int(addr)+i)&0xFFFF]
	}
	return out
}

func (m *fakeMachine) WriteMem(addr uint16, data []byte) {
	for i, b := range data {
		m.mem[(int(addr)+i)&0xFFFF] = b
	}
}

func (m *fakeMachine) ReadPort(port uint16) uint8 {
	if m.ports == nil {
		return 0
	}
	return m.ports[port]
}

func (m *fakeMachine) WritePort(port uint16, value uint8) {
	if m.ports == nil {
		m.ports = map[uint16]uint8{}
	}
	m.ports[port] = value
}

// SnapshotBytes returns a trivial blob that encodes the current PC, enough to prove a round trip
// through READ_STATE/WRITE_STATE without pulling in the real .zxs format.
func (m *fakeMachine) SnapshotBytes() ([]byte, error) {
	return []byte{byte(m.regs.PC), byte(m.regs.PC >> 8)}, nil
}

func (m *fakeMachine) RestoreBytes(data []byte) error {
	if len(data) >= 2 {
		m.regs.PC = uint16(data[0]) | uint16(data[1])<<8
	}
	return nil
}

// Engine is nil for the stage-1/2 fake: its tests exercise registers, memory, ports and state,
// none of which need the engine. The execution and breakpoint tests use execMachine (exec_test.go),
// which is backed by a real engine over a tiny stepper.
func (m *fakeMachine) Engine() *debug.Engine { return nil }

// serve runs a session over one end of a pipe on its own goroutine and hands the other end to the
// test as a client. extensionsOn selects the DZENRP switch. The session's Serve error is sent on
// the returned channel when it ends.
func serve(t *testing.T, m dzrp.Machine, host dzrp.Host, extensionsOn bool) (*dzrptest.Client, chan error) {
	t.Helper()
	a, b := net.Pipe()
	errc := make(chan error, 1)
	go func() { errc <- dzrp.NewSession(a, m, host, extensionsOn).Serve() }()
	t.Cleanup(func() { b.Close(); a.Close() })
	return dzrptest.New(b), errc
}

// A DeZog-shaped CMD_INIT (version 2.2.0) gets error 0, our version 2.2.0, the bound machine's
// type, and our name.
func TestInitHandshake(t *testing.T) {
	c, _ := serve(t, &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX 0.51.0 (build 1)"}, nil, true)
	errByte, ver, mt, name, err := c.Init(2, 2, 0, "DeZog v3.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if errByte != dzrp.ErrOK {
		t.Errorf("init error byte %d, want 0", errByte)
	}
	if ver != [3]byte{2, 2, 0} {
		t.Errorf("responder version %v, want 2.2.0", ver)
	}
	if mt != dzrp.MachineZX48K {
		t.Errorf("machine type %d, want ZX48K", mt)
	}
	if name != "ZenZX 0.51.0 (build 1)" {
		t.Errorf("responder name %q", name)
	}
}

// A client whose major is not 2 gets the error byte set, with the version still filled in so it
// can judge from the bytes (DeZog disconnects on the version, not on our error).
func TestInitRefusesWrongMajor(t *testing.T) {
	c, _ := serve(t, &fakeMachine{typ: dzrp.MachineZX128K, name: "ZenZX"}, nil, true)
	errByte, ver, _, _, err := c.Init(3, 0, 0, "DeZog v4")
	if err != nil {
		t.Fatal(err)
	}
	if errByte != dzrp.ErrGeneral {
		t.Errorf("a 3.x client got error byte %d, want 1", errByte)
	}
	if ver != [3]byte{2, 2, 0} {
		t.Errorf("version not reported truthfully on refusal: %v", ver)
	}
}

// The supported-commands bitfield names exactly the v1 set, and includes the DZENRP commands only
// when the extension is on.
func TestSupportedCommands(t *testing.T) {
	want := []dzrp.CmdID{
		dzrp.CmdInit, dzrp.CmdClose, dzrp.CmdGetSupportedCommands, dzrp.CmdLoopback,
		dzrp.CmdGetRegisters, dzrp.CmdSetRegister, dzrp.CmdReadMem, dzrp.CmdReadMemBlocks, dzrp.CmdWriteMem,
		dzrp.CmdWriteBank, dzrp.CmdSetSlot, dzrp.CmdSetBorder, dzrp.CmdInterruptOnOff,
		dzrp.CmdReadPort, dzrp.CmdWritePort, dzrp.CmdReadState, dzrp.CmdWriteState,
		dzrp.CmdContinue, dzrp.CmdPause, dzrp.CmdAddBreakpoint, dzrp.CmdRemoveBreakpoint,
		dzrp.CmdAddWatchpoint, dzrp.CmdRemoveWatchpoint,
	}
	ext := []dzrp.CmdID{dzrp.CmdGetMachines, dzrp.CmdSelectMachine, dzrp.CmdGetMachineInfo, dzrp.CmdGetSymbols}

	// Extensions on: the v1 set plus the four extension commands, and nothing else.
	c, _ := serve(t, &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}, nil, true)
	got, err := c.SupportedCommands()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range append(append([]dzrp.CmdID{}, want...), ext...) {
		if !got[id] {
			t.Errorf("extensions on: command %d not advertised", id)
		}
		delete(got, id)
	}
	if len(got) != 0 {
		t.Errorf("extensions on: unexpected commands advertised: %v", got)
	}

	// Extensions off: the v1 set only, no bit above 51.
	c2, _ := serve(t, &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}, nil, false)
	got2, err := c2.SupportedCommands()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ext {
		if got2[id] {
			t.Errorf("extensions off: extension command %d advertised", id)
		}
	}
	for id := range got2 {
		if id > 51 {
			t.Errorf("extensions off: command %d > 51 advertised", id)
		}
	}
}

// With the extension off, a DZENRP command is answered with error byte 2 and nothing else.
func TestExtensionOff(t *testing.T) {
	c, _ := serve(t, &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}, nil, false)
	resp, err := c.Do(dzrp.CmdGetMachines, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Payload) != 1 || resp.Payload[0] != dzrp.ErrExtensionOff {
		t.Errorf("CMD_GET_MACHINES off: payload %v, want [2]", resp.Payload)
	}
}

// LOOPBACK echoes its data.
func TestLoopback(t *testing.T) {
	c, _ := serve(t, &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}, nil, true)
	data := []byte{1, 2, 3, 4, 5}
	resp, err := c.Do(dzrp.CmdLoopback, data)
	if err != nil {
		t.Fatal(err)
	}
	if string(resp.Payload) != string(data) {
		t.Errorf("loopback echoed %v, want %v", resp.Payload, data)
	}
}

// The sequence number is a whole byte, echoed as sent: DeZog counts 1 to 255 and wraps to 1, so
// a session answers its 16th, 17th ... 300th command with that command's number, never 0 (which is
// a notification and would leave the client waiting for ever). The server used to mask the byte
// to 4 bits; the first live DeZog session to pass fifteen commands hung on the sixteenth.
func TestSequenceNumbersRunToTwoFiveFive(t *testing.T) {
	c, _ := serve(t, &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}, nil, true)
	for i := 1; i <= 300; i++ {
		data := []byte{byte(i)}
		seq, err := c.Send(dzrp.CmdLoopback, data)
		if err != nil {
			t.Fatal(err)
		}
		if seq == 0 || (i <= 255 && int(seq) != i) || (i > 255 && int(seq) != i-255) {
			t.Fatalf("command %d sent with seq %d", i, seq)
		}
		resp, err := c.ReadResponse()
		if err != nil {
			t.Fatal(err)
		}
		if resp.Seq != seq {
			t.Fatalf("command %d (seq %d) answered with seq %d", i, seq, resp.Seq)
		}
		if string(resp.Payload) != string(data) {
			t.Fatalf("command %d echoed %v, want %v", i, resp.Payload, data)
		}
	}
}

// CLOSE ends the session cleanly (Serve returns nil).
func TestClose(t *testing.T) {
	c, errc := serve(t, &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}, nil, true)
	if _, err := c.Do(dzrp.CmdClose, nil); err != nil {
		t.Fatal(err)
	}
	if err := <-errc; err != nil {
		t.Errorf("Serve after CLOSE returned %v, want nil", err)
	}
}

// With the extension on and a single machine (no Host), CMD_GET_MACHINES lists one machine, id 1.
func TestGetMachinesSingle(t *testing.T) {
	c, _ := serve(t, &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX 48K"}, nil, true)
	resp, err := c.Do(dzrp.CmdGetMachines, nil)
	if err != nil {
		t.Fatal(err)
	}
	// error byte, then count.
	if len(resp.Payload) < 2 || resp.Payload[0] != dzrp.ErrOK {
		t.Fatalf("payload %v", resp.Payload)
	}
	if count := resp.Payload[1]; count != 1 {
		t.Errorf("machine count %d, want 1", count)
	}
}

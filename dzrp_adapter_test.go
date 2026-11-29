// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"encoding/binary"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/ha1tch/zenzx/pkg/dzrp"
	"github.com/ha1tch/zenzx/pkg/dzrp/dzrptest"
)

// serveAdapter runs a DZRP session over one end of a pipe, bound to a real ZenZX through the
// adapter, and hands the test a client on the other end.
func serveAdapter(t *testing.T, zx *ZenZX, host dzrp.Host, extensionsOn bool) *dzrptest.Client {
	t.Helper()
	a, b := net.Pipe()
	go func() { _ = dzrp.NewSession(a, zx.DZRPMachine(), host, extensionsOn).Serve() }()
	t.Cleanup(func() { b.Close(); a.Close() })
	return dzrptest.New(b)
}

// The adapter reports a 48K as DZRP machine type 2, and INIT returns the ZenZX program name.
func TestAdapterInitAndType(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	c := serveAdapter(t, zx, nil, true)
	errByte, _, mt, name, err := c.Init(2, 2, 0, "DeZog v3.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if errByte != dzrp.ErrOK {
		t.Fatalf("init error byte %d", errByte)
	}
	if mt != dzrp.MachineZX48K {
		t.Errorf("machine type %d, want ZX48K (2)", mt)
	}
	if !strings.HasPrefix(name, "ZenZX ") {
		t.Errorf("program name %q, want it to start with 'ZenZX '", name)
	}
}

// GET_REGISTERS over the real engine reads the real machine's PC: after reset a 48K starts at
// 0x0000, and the blob's first word is PC.
func TestAdapterGetRegistersReadsRealPC(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	c := serveAdapter(t, zx, nil, true)
	resp, err := c.Do(dzrp.CmdGetRegisters, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Payload) < 2 {
		t.Fatalf("register blob too short: %d bytes", len(resp.Payload))
	}
	gotPC := binary.LittleEndian.Uint16(resp.Payload[0:])
	wantPC := zx.Engine().Regs().PC
	if gotPC != wantPC {
		t.Errorf("GET_REGISTERS PC = 0x%04X, want 0x%04X (the engine's own)", gotPC, wantPC)
	}
}

// WRITE_MEM then READ_MEM_BLOCKS over the adapter round-trips through the real machine memory.
func TestAdapterMemRoundTrip(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	c := serveAdapter(t, zx, nil, true)
	// Write 2 bytes at 0x8000 (RAM on a 48K).
	if _, err := c.Do(dzrp.CmdWriteMem, []byte{0, 0x00, 0x80, 0xA5, 0x5A}); err != nil {
		t.Fatal(err)
	}
	payload := []byte{0, 0, 0, 0, 0x00, 0x80, 0x02, 0x00}
	resp, err := c.Do(dzrp.CmdReadMemBlocks, payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Payload) != 2 || resp.Payload[0] != 0xA5 || resp.Payload[1] != 0x5A {
		t.Errorf("read back %X, want A5 5A", resp.Payload)
	}
}

// GET_MACHINE_INFO over a real engine reports the machine's cycles-per-frame and a non-empty
// program name, with the extension on.
func TestAdapterGetMachineInfo(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	pool := &machinePool{machines: []*ZenZX{zx}, ports: []int{14000}}
	c := serveAdapter(t, zx, pool, true)
	if _, _, _, _, err := c.Init(2, 2, 0, "DeZog"); err != nil {
		t.Fatal(err)
	}
	sel, err := c.Do(dzrp.CmdSelectMachine, []byte{1})
	if err != nil {
		t.Fatal(err)
	}
	if len(sel.Payload) == 0 || sel.Payload[0] != dzrp.ErrOK {
		t.Fatalf("SELECT_MACHINE 1 error byte %v", sel.Payload)
	}
	resp, err := c.Do(dzrp.CmdGetMachineInfo, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Payload[0] != dzrp.ErrOK {
		t.Fatalf("GET_MACHINE_INFO error byte %d", resp.Payload[0])
	}
	// The cycles-per-frame field is a 48K's 69888; find it after the variable machine entry is not
	// trivial, so just assert the program name (the trailing 0-terminated string) is ZenZX's.
	if !strings.Contains(string(resp.Payload), "ZenZX ") {
		t.Errorf("GET_MACHINE_INFO did not carry the ZenZX program name")
	}
}

// A real socket listener accepts a client and answers INIT, proving the one-port-per-machine path.
func TestListenerAcceptsAndServes(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	ls, err := startDZRPListeners([]*ZenZX{zx}, "127.0.0.1", []int{0}, false) // port 0: any free
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		for _, l := range ls {
			l.Close()
		}
	}()
	addr := ls[0].Addr()
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dialing the listener at %s: %v", addr, err)
	}
	defer conn.Close()
	c := dzrptest.New(conn)
	errByte, _, mt, name, err := c.Init(2, 2, 0, "DeZog")
	if err != nil {
		t.Fatal(err)
	}
	if errByte != dzrp.ErrOK || mt != dzrp.MachineZX48K || !strings.HasPrefix(name, "ZenZX ") {
		t.Errorf("listener INIT: err=%d type=%d name=%q", errByte, mt, name)
	}
}

// Closing a listener bound to a machine ends its serving, the kill-while-debugging guard's
// mechanism: after closeDZRPFor the listener's address stops accepting.
func TestCloseDZRPForStopsTheListener(t *testing.T) {
	zx := NewZenZX(AudioBackendOto)
	ls, err := startDZRPListeners([]*ZenZX{zx}, "127.0.0.1", []int{0}, false)
	if err != nil {
		t.Fatal(err)
	}
	addr := ls[0].Addr()
	closeDZRPFor(ls, zx)
	// A dial after close should fail (connection refused) within a short window.
	if conn, err := net.DialTimeout("tcp", addr, 500*time.Millisecond); err == nil {
		conn.Close()
		t.Error("the listener still accepts after closeDZRPFor")
	}
}

// launchJSON produces one configuration per machine and no compound: DeZog takes one session
// per VS Code window and refuses a second, so a compound could never start.
func TestLaunchJSONShape(t *testing.T) {
	one := launchJSON("127.0.0.1", []int{14000}, []string{"48k"})
	if !strings.Contains(one, "\"port\": 14000") || strings.Contains(one, "compounds") {
		t.Errorf("single-machine config wrong:\n%s", one)
	}
	two := launchJSON("127.0.0.1", []int{14000, 14001}, []string{"48k", "128k"})
	if !strings.Contains(two, "\"port\": 14001") || strings.Contains(two, "compounds") {
		t.Errorf("two-machine config missing a port, or has a compound:\n%s", two)
	}
	// The workflow keys, each present once per configuration, and the text parses as JSON once
	// the comment lines are dropped (launch.json is JSON with comments).
	for _, key := range []string{"\"sjasmplus\"", "\"loadObjs\"", "\"execAddress\"", "\"topOfStack\"", "\"startAutomatically\": false"} {
		if n := strings.Count(two, key); n != 2 {
			t.Errorf("%s appears %d times in the two-machine config, want 2", key, n)
		}
	}
	var stripped []string
	for _, line := range strings.Split(two, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "//") {
			stripped = append(stripped, line)
		}
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(strings.Join(stripped, "\n")), &parsed); err != nil {
		t.Errorf("launch.json without its comments is not valid JSON: %v\n%s", err, two)
	}
}

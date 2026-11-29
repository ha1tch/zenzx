// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"net"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ha1tch/zenzx/pkg/debug"
)

// viewNames lists an engine's views as group/name, sorted, for exact comparison.
func viewNames(e *debug.Engine) []string {
	var out []string
	for _, g := range e.ViewGroups() {
		for _, v := range g.Views {
			out = append(out, g.Name+"/"+v.Name)
		}
	}
	sort.Strings(out)
	return out
}

// Two machines served to two debug clients keep two watch lists that have nothing in common:
// each client's watchpoints land only in its machine's engine, a view set in one machine's own
// debugger is not in the other's, removing a watch through one client leaves the other machine's
// list as it was, and INIT from one client clears only that machine. (The firing side -- a watch
// stops only its own machine -- is TestE2EConcurrentWatchesArePerMachine.)
func TestE2ETwoClientsTwoDisjointWatchLists(t *testing.T) {
	machines, ports := twoMachineServerMachines(t)
	c1 := dial(t, ports[0])
	c2 := dial(t, ports[1])
	if _, err := c1.Init(2, 2, 0, "client one"); err != nil {
		t.Fatal(err)
	}
	if _, err := c2.Init(2, 2, 0, "client two"); err != nil {
		t.Fatal(err)
	}
	e1, e2 := machines[0].Engine(), machines[1].Engine()

	// Client 1: two watchpoints; client 2: one, elsewhere. Machine 1's own debugger: a view.
	for _, a := range []uint16{0x9000, 0x9001} {
		if eb, err := c1.AddWatchpoint(a, 1, 2); err != nil || eb != 0 {
			t.Fatalf("c1 AddWatchpoint %04X: %v / %d", a, err, eb)
		}
	}
	if eb, err := c2.AddWatchpoint(0xA000, 1, 2); err != nil || eb != 0 {
		t.Fatalf("c2 AddWatchpoint: %v / %d", err, eb)
	}
	e1.SetView("Variables", debug.View{Addr: 0x8034, Name: "RESULT", Len: 1})
	time.Sleep(100 * time.Millisecond)

	want1 := []string{"Remote Debugger/wp_9000", "Remote Debugger/wp_9001", "Variables/RESULT"}
	want2 := []string{"Remote Debugger/wp_A000"}
	if got := viewNames(e1); strings.Join(got, ",") != strings.Join(want1, ",") {
		t.Errorf("machine 1 views %v, want %v", got, want1)
	}
	if got := viewNames(e2); strings.Join(got, ",") != strings.Join(want2, ",") {
		t.Errorf("machine 2 views %v, want %v", got, want2)
	}

	// Remove one through client 1: machine 2 is untouched.
	if eb, err := c1.RemoveWatchpoint(0x9000, 1, 2); err != nil || eb != 0 {
		t.Fatalf("c1 RemoveWatchpoint: %v / %d", err, eb)
	}
	time.Sleep(50 * time.Millisecond)
	if got := viewNames(e1); strings.Join(got, ",") != "Remote Debugger/wp_9001,Variables/RESULT" {
		t.Errorf("machine 1 after remove: %v", got)
	}
	if got := viewNames(e2); strings.Join(got, ",") != strings.Join(want2, ",") {
		t.Errorf("machine 2 after a remove on machine 1: %v, want %v", got, want2)
	}

	// INIT from client 2 (a restarted debug session on machine 2) clears machine 2 only.
	if _, err := c2.Init(2, 2, 0, "client two again"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if got := viewNames(e2); len(got) != 0 {
		t.Errorf("machine 2 after its client's INIT: %v, want none", got)
	}
	if got := viewNames(e1); strings.Join(got, ",") != "Remote Debugger/wp_9001,Variables/RESULT" {
		t.Errorf("machine 1 after machine 2's INIT: %v", got)
	}
}

// twoMachineServerMachines is twoMachineServer with the machines handed back too, for a test that
// reads their engines directly.
func twoMachineServerMachines(t *testing.T) ([]*ZenZX, []int) {
	t.Helper()
	m48 := NewZenZX(AudioBackendOto)
	m128 := NewZenZX(AudioBackendOto)
	m128.is128K = true
	machines := []*ZenZX{m48, m128}
	ls, err := startDZRPListeners(machines, "127.0.0.1", []int{0, 0}, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, l := range ls {
			l.Close()
		}
	})
	var ports []int
	for _, l := range ls {
		_, portStr, _ := net.SplitHostPort(l.Addr())
		p, _ := strconv.Atoi(portStr)
		ports = append(ports, p)
	}
	return machines, ports
}

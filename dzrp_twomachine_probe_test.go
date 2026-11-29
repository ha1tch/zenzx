// Copyright (c) 2026 haitch
//go:build headless

package zenzx

import (
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/ha1tch/zenzx/pkg/dzrpclient"
)

// Two machines, two DZRP listeners, two independent clients at once: each sees its own machine's
// memory and registers, with no crosstalk. This is the -multi debugging story (each machine on its
// own port, e.g. 14000/14001), proven over real sockets.
func TestDZRPTwoMachinesConcurrent(t *testing.T) {
	m1 := NewZenZX(AudioBackendOto) // machine 1: 48k
	m2 := NewZenZX(AudioBackendOto) // machine 2: 128k, to make them visibly distinct
	m2.is128K = true

	ls, err := startDZRPListeners([]*ZenZX{m1, m2}, "127.0.0.1", []int{0, 0}, false)
	if err != nil {
		t.Fatal(err)
	}
	setDZRPHold(ls, true)
	t.Cleanup(func() {
		for _, l := range ls {
			l.Close()
		}
	})

	port := func(i int) int { _, p, _ := net.SplitHostPort(ls[i].Addr()); n, _ := strconv.Atoi(p); return n }
	dial := func(i int) *dzrpclient.Client {
		c, err := dzrpclient.Dial(net.JoinHostPort("127.0.0.1", strconv.Itoa(port(i))), 2*time.Second)
		if err != nil {
			t.Fatalf("dial machine %d: %v", i+1, err)
		}
		t.Cleanup(func() { c.Close() })
		return c
	}

	c1, c2 := dial(0), dial(1)
	i1, _ := c1.Init(2, 2, 0, "m1")
	i2, _ := c2.Init(2, 2, 0, "m2")
	if i1.MachineType != 2 {
		t.Errorf("machine 1 type %d, want 2 (48K)", i1.MachineType)
	}
	if i2.MachineType != 3 {
		t.Errorf("machine 2 type %d, want 3 (128K)", i2.MachineType)
	}

	// Write distinct programs into each machine's 0x8000, interleaved, then read both back: no
	// crosstalk, each socket drives only its own machine.
	p1 := []byte{0x3E, 0x11, 0x18, 0xFE} // LD A,0x11 / JR $
	p2 := []byte{0x3E, 0x22, 0x18, 0xFE} // LD A,0x22 / JR $
	if err := c1.WriteMem(0x8000, p1); err != nil {
		t.Fatal(err)
	}
	if err := c2.WriteMem(0x8000, p2); err != nil {
		t.Fatal(err)
	}
	g1, _ := c1.ReadMem(0x8000, 4)
	g2, _ := c2.ReadMem(0x8000, 4)
	t.Logf("machine 1 @0x8000 = % X   machine 2 @0x8000 = % X", g1, g2)
	if g1[1] != 0x11 {
		t.Errorf("machine 1 byte = %02X, want 11 (crosstalk?)", g1[1])
	}
	if g2[1] != 0x22 {
		t.Errorf("machine 2 byte = %02X, want 22 (crosstalk?)", g2[1])
	}
}

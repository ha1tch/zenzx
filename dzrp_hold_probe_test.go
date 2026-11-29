// Copyright (c) 2026 haitch
//go:build headless

package zenzx

import (
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/ha1tch/zenzx/pkg/dzrpclient"
)

// A held machine (the -dzrp-break model) does not advance on its own: PC stays at the entry across
// time until the debugger continues/steps. This is "start paused".
func TestDZRPHoldKeepsPCAtEntry(t *testing.T) {
	demo := []byte{0x21, 0x00, 0x90, 0x36, 0x2A, 0x2C, 0xC3, 0x03, 0x80}
	bin := t.TempDir() + "/demo.bin"
	if err := os.WriteFile(bin, demo, 0o644); err != nil {
		t.Fatal(err)
	}

	m := NewZenZX(AudioBackendOto)
	if err := m.LoadBIN(bin, 0x8000, 0x8000); err != nil {
		t.Fatal(err)
	}

	ls, err := startDZRPListeners([]*ZenZX{m}, "127.0.0.1", []int{0}, false)
	if err != nil {
		t.Fatal(err)
	}
	setDZRPHold(ls, true)
	t.Cleanup(func() {
		for _, l := range ls {
			l.Close()
		}
	})

	// Drive the entry-point frame loop by hand the way main() would, to prove the hold stops it
	// from advancing the machine. Without the hold this loop would run the CPU off the entry.
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
				if !dzrpHeld(ls, m) {
					m.RunTurboAwareFrame(false)
				}
				time.Sleep(time.Millisecond)
			}
		}
	}()
	defer close(stop)

	_, portStr, _ := net.SplitHostPort(ls[0].Addr())
	port, _ := strconv.Atoi(portStr)
	c, err := dzrpclient.Dial(net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.Init(2, 2, 0, "hold"); err != nil {
		t.Fatal(err)
	}

	r1, _ := c.GetRegisters()
	time.Sleep(150 * time.Millisecond) // real time during which a free-running CPU would move
	r2, _ := c.GetRegisters()
	if r1.PC != 0x8000 || r2.PC != 0x8000 {
		t.Fatalf("held machine PC moved: %04X -> %04X, want 0x8000 both", r1.PC, r2.PC)
	}
}

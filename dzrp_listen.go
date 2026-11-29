// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"fmt"
	"net"
	"os"
	"sync"

	"github.com/ha1tch/zenzx/pkg/dzrp"
)

// DZRP/DZENRP listeners (docs/proposals/dzenrp.md sections 3 and 5). One listener per machine, on
// its own port (base 14000, +1 per machine), each accepting one DeZog client at a time. A stock
// DeZog client connects to one port and debugs that machine; a DZENRP-aware client gets every
// machine over one socket through the extension's GET_MACHINES/SELECT, which is why each listener's
// Host is the whole pool, not just its own machine.

// dzrpListener serves one machine's port. It accepts a single client at a time: DZRP is a
// one-debugger protocol, so while one client is attached a second connection waits until the first
// closes.
type dzrpListener struct {
	ln      net.Listener
	pool    *machinePool
	machine *ZenZX
	plain   bool // -dzrp-plain: advertise plain DZRP, extensions off
	// hold freezes the machine in the entry point's frame loop so it does not free-run underneath
	// a debugger: the machine only advances when a DZRP session drives it (CMD_CONTINUE/step). This
	// is DeZog's attach-halted model -- the program is resident at its entry and the debugger
	// decides when it runs. Set by -dzrp-break (on by default when -dzrp is on). Read by dzrpHeld.
	hold bool
	mu   sync.Mutex
	cur  net.Conn
	done bool
}

// machinePool is the dzrp.Host over the running machines: it lists them and selects one by id. Ids
// are 1-based and stable for the run (the machine's position in the dock).
type machinePool struct {
	machines []*ZenZX
	ports    []int
}

func (p *machinePool) Machines() []dzrp.MachineInfo {
	out := make([]dzrp.MachineInfo, 0, len(p.machines))
	for i, zx := range p.machines {
		m := dzrpMachine{zx: zx}
		port := 0
		if i < len(p.ports) {
			port = p.ports[i]
		}
		out = append(out, dzrp.MachineInfo{
			ID:         byte(i + 1),
			Type:       m.Type(),
			Model:      getModelName(zx),
			CPU:        cpuName(zx),
			ClockHz:    clockHzOf(zx),
			ListenPort: uint16(port),
			Listening:  true,
			Display:    fmt.Sprintf("Machine %d - %s", i+1, getModelName(zx)),
		})
	}
	return out
}

func (p *machinePool) Select(id byte) (dzrp.Machine, bool) {
	i := int(id) - 1
	if i < 0 || i >= len(p.machines) {
		return nil, false
	}
	return dzrpMachine{zx: p.machines[i]}, true
}

// cpuName is the CPU string for CMD_GET_MACHINES: Z80N on a Next, Z80 otherwise.
func cpuName(zx *ZenZX) string {
	if zx.memory != nil && zx.memory.isNext {
		return "Z80N"
	}
	return "Z80"
}

// clockHzOf is the CPU clock for CMD_GET_MACHINES. The classic machines run at 3.5 MHz; the Next's
// base clock is 3.5 MHz too (it can go faster, but the base rate is what a debugger reports).
func clockHzOf(zx *ZenZX) uint32 { return 3_500_000 }

// setDZRPLogging turns wire logging on or off for every DZRP session opened afterwards (the -dzrp-log
// flag). On, each session logs every command received and every response/notification sent, to
// stderr. It is a thin pass-through to the dzrp package's session logger so the entry points need
// not import the package directly.
func setDZRPLogging(on bool) {
	if on {
		dzrp.SetSessionLogger(func(format string, args ...any) {
			fmt.Fprintf(os.Stderr, format+"\n", args...)
		})
		return
	}
	dzrp.SetSessionLogger(nil)
}

// startDZRPListeners opens a listener for each machine on its port and starts accepting. On an
// error the listeners already opened are closed. plain selects -dzrp-plain (extensions off). The
// returned listeners are closed by the caller on shutdown (before the machines are torn down --
// see the teardown note in the dock).
func startDZRPListeners(machines []*ZenZX, host string, ports []int, plain bool) ([]*dzrpListener, error) {
	pool := &machinePool{machines: machines, ports: ports}
	var out []*dzrpListener
	for i, port := range ports {
		ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, port))
		if err != nil {
			for _, open := range out {
				open.Close()
			}
			return nil, fmt.Errorf("machine %d: dzrp listen: %w", i+1, err)
		}
		l := &dzrpListener{ln: ln, pool: pool, machine: machines[i], plain: plain}
		out = append(out, l)
		go l.accept()
	}
	return out, nil
}

// setDZRPHold marks every listener's machine as debug-held (-dzrp-break): the entry point's frame
// loop must not advance a held machine, so it sits at its entry until a DZRP session continues or
// steps it. Called once at startup when break-on-attach is on.
func setDZRPHold(listeners []*dzrpListener, hold bool) {
	for _, l := range listeners {
		l.mu.Lock()
		l.hold = hold
		l.mu.Unlock()
	}
}

// dzrpHeld reports whether the given machine is debug-held by any listener, so the entry point's
// frame loop can skip ticking it. A held machine advances only through its DZRP session.
func dzrpHeld(listeners []*dzrpListener, zx *ZenZX) bool {
	for _, l := range listeners {
		if l.machine == zx {
			l.mu.Lock()
			h := l.hold
			l.mu.Unlock()
			return h
		}
	}
	return false
}

// closeDZRPFor closes the listener bound to the given machine, ending any session acting on it.
// Called when a machine is torn down (the deck's onMachineGone hook), before the machine goes, so
// no remote session is left in an undefined state. A machine with no listener is a no-op.
func closeDZRPFor(listeners []*dzrpListener, zx *ZenZX) {
	for _, l := range listeners {
		if l.machine == zx {
			l.Close()
		}
	}
}

// accept serves one client at a time. Each accepted connection runs a session to completion before
// the next is served; a second client that connects meanwhile waits in the TCP backlog.
func (l *dzrpListener) accept() {
	for {
		conn, err := l.ln.Accept()
		if err != nil {
			return // the listener was closed
		}
		l.mu.Lock()
		if l.done {
			l.mu.Unlock()
			conn.Close()
			return
		}
		l.cur = conn
		l.mu.Unlock()

		sess := dzrp.NewSession(conn, l.machine.DZRPMachine(), l.pool, !l.plain)
		_ = sess.Serve() // a client disconnect or CMD_CLOSE ends the session; errors end this client
		conn.Close()

		l.mu.Lock()
		l.cur = nil
		stop := l.done
		l.mu.Unlock()
		if stop {
			return
		}
	}
}

// Addr is the address the listener is on, for the clipboard config and tests.
func (l *dzrpListener) Addr() string {
	if l.ln == nil {
		return ""
	}
	return l.ln.Addr().String()
}

// Close stops the listener and drops any current client. It is called on shutdown before the
// machines are destroyed, so no session is left acting on a machine that is going away (the
// kill-while-debugging fix).
func (l *dzrpListener) Close() {
	l.mu.Lock()
	l.done = true
	ln := l.ln
	conn := l.cur
	l.cur = nil
	l.mu.Unlock()
	if ln != nil {
		ln.Close()
	}
	if conn != nil {
		conn.Close()
	}
}

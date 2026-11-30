//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"fmt"
	"strings"
	"sync"
)

// The DZRP service of the window: the listeners of the running machines, started by -dzrp on at
// launch or by Help and Tools > Developer > Start DeZog server at any time, and stopped from the
// same row. A program started with no flags (an installer's shortcut, a double click) can serve
// DeZog without being restarted; while it does not, the DeZog configuration rows are disabled,
// since there is no configuration to give.

type dzrpService struct {
	mu        sync.Mutex
	listeners []*dzrpListener
	host      string
	plain     bool
	port      int // the base port
	hold      bool
}

// Start opens a listener a machine, in order, from the base port, holds the machines when hold
// says (-dzrp-break: at launch, where the machines sit at their entry; not from the menu, where
// they are already running), and stores the DeZog configuration for the menu's rows.
func (s *dzrpService) Start(machines []*ZenZX, models []string, hold bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.listeners) > 0 {
		return nil
	}
	ports := dzrpPorts(s.port, len(machines))
	ls, err := startDZRPListeners(machines, s.host, ports, s.plain)
	if err != nil {
		return err
	}
	setDZRPHold(ls, hold)
	s.listeners = ls
	s.hold = hold
	ports = ports[:0]
	for _, l := range ls {
		ports = append(ports, portOf(l.Addr()))
	}
	attachDZRPConfig(nil, s.host, ports, models)
	return nil
}

// Stop closes the listeners, dropping any client, and takes the configuration away.
func (s *dzrpService) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.listeners {
		l.Close()
	}
	s.listeners = nil
	detachDZRPConfig()
}

// On reports whether the service is serving.
func (s *dzrpService) On() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.listeners) > 0
}

// Held reports whether a machine is held for its remote debugger (dzrpHeld).
func (s *dzrpService) Held(zx *ZenZX) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return dzrpHeld(s.listeners, zx)
}

// CloseFor closes the listener of a machine that is going away (closeDZRPFor).
func (s *dzrpService) CloseFor(zx *ZenZX) {
	s.mu.Lock()
	defer s.mu.Unlock()
	closeDZRPFor(s.listeners, zx)
}

// Addrs lists where the listeners are, for a notice.
func (s *dzrpService) Addrs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, l := range s.listeners {
		out = append(out, l.Addr())
	}
	return out
}

// portOf is the port of a listener's address ("127.0.0.1:14000" -> 14000): the one the OS gave
// when the base port was 0, as a test asks.
func portOf(addr string) int {
	i := strings.LastIndex(addr, ":")
	if i < 0 {
		return 0
	}
	var p int
	fmt.Sscanf(addr[i+1:], "%d", &p)
	return p
}

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp

// The DZENRP extension handlers (docs/proposals/dzenrp.md section 2). Every response begins with
// an error byte (0 ok, 1 no such machine, 2 extension off) before its body, so a client tells a
// refusal from data. The machine list and select need only the Host interface; machine info and
// symbols read the bound machine's engine (its symbol table and breakpoint/watchpoint counts).

// onePool builds a one-machine Host from the bound machine, for a single-machine run that passes
// no Host. Its id is 1 and it offers no other machine.
type onePool struct{ m Machine }

func (p onePool) Machines() []MachineInfo {
	return []MachineInfo{{ID: 1, Type: p.m.Type(), Display: p.m.ProgramName()}}
}
func (p onePool) Select(id byte) (Machine, bool) {
	if id == 1 {
		return p.m, true
	}
	return nil, false
}

func (s *Session) pool() Host {
	if s.host != nil {
		return s.host
	}
	return onePool{m: s.machine}
}

// handleGetMachines answers CMD_GET_MACHINES: the error byte (always 0 here), the machine count,
// then each machine's entry. Sending it subscribed the session to NTF_MACHINES_CHANGED (set in
// handleExtension).
func (s *Session) handleGetMachines(cmd Command) error {
	var p buf
	p.byte(ErrOK)
	p.bytes(machinesBody(s.pool().Machines()))
	return WriteResponse(s.conn, cmd.Seq, p.b)
}

// machinesBody is the shared body of CMD_GET_MACHINES and NTF_MACHINES_CHANGED (the latter
// without the leading error byte): the count then each entry.
func machinesBody(ms []MachineInfo) []byte {
	var p buf
	p.byte(byte(len(ms)))
	for _, m := range ms {
		p.byte(m.ID)
		p.byte(byte(m.Type))
		p.str(m.Model)
		p.str(m.CPU)
		p.long(m.ClockHz)
		p.word(m.ListenPort)
		var flags byte
		if m.Listening {
			flags |= 1
		}
		if m.Stopped {
			flags |= 1 << 2
		}
		p.byte(flags)
		p.str(m.Display)
	}
	return p.b
}

// handleSelectMachine answers CMD_SELECT_MACHINE: binds the session to the machine of the given
// id and returns its type, or the no-such-machine error.
func (s *Session) handleSelectMachine(cmd Command) error {
	r := reader{b: cmd.Payload}
	id := r.byte()
	m, ok := s.pool().Select(id)
	var p buf
	if !ok {
		p.byte(ErrNoMachine)
		return WriteResponse(s.conn, cmd.Seq, p.b)
	}
	s.machine = m
	p.byte(ErrOK)
	p.byte(byte(m.Type()))
	return WriteResponse(s.conn, cmd.Seq, p.b)
}

// handleGetMachineInfo answers CMD_GET_MACHINE_INFO: the selected machine's CMD_GET_MACHINES entry,
// then its frame rate, cycles per frame, ROM size, and symbol/breakpoint/watchpoint/stop-condition
// counts read from the engine, and the program name. ROM size and the per-model frame rate are
// coarse in v1 (16K and 50 Hz); a per-model refinement is a follow-on item.
func (s *Session) handleGetMachineInfo(cmd Command) error {
	if s.machine == nil {
		return WriteResponse(s.conn, cmd.Seq, []byte{ErrNoMachine})
	}
	sel := s.boundEntry()

	var p buf
	p.byte(ErrOK)
	p.bytes(machineEntry(sel))

	// Frame rate (Hz) and cycles per frame come from the machine; ROM size and the symbol/
	// breakpoint/watchpoint/stop-condition counts from the engine. A machine with no engine
	// reports zero counts.
	var symCount, bpCount, wpCount, stopCount int
	if e := s.machine.Engine(); e != nil {
		if syms := e.Symbols(); syms != nil {
			symCount = syms.Len()
		}
		bpCount = len(e.Breaks())
		wpCount = len(e.Watches())
		stopCount = e.ViewCount()
	}
	cyclesPerFrame := uint32(0)
	if fc, ok := s.machine.(interface{ CyclesPerFrame() int }); ok {
		if n := fc.CyclesPerFrame(); n > 0 {
			cyclesPerFrame = uint32(n)
		}
	}

	p.byte(50)             // frame rate (Hz): PAL, the classic models and the Next's base timing
	p.long(cyclesPerFrame) // 0 if the machine does not report it
	p.word(0x4000)         // ROM size: 16K, the classic ROM slot; a per-model refinement is a follow-on
	p.word(uint16(symCount))
	p.byte(byte(bpCount))
	p.byte(byte(wpCount))
	p.byte(byte(stopCount))
	p.str(s.machine.ProgramName())
	return WriteResponse(s.conn, cmd.Seq, p.b)
}

// boundEntry is the pool entry for the session's bound machine, matched by identity through the
// pool's Select so the id, port and display name are the pool's own. Falls back to a minimal entry
// from the machine itself when no pool entry matches (the single-machine onePool case).
func (s *Session) boundEntry() MachineInfo {
	for _, m := range s.pool().Machines() {
		if sel, ok := s.pool().Select(m.ID); ok && sel == s.machine {
			return m
		}
	}
	return MachineInfo{ID: 1, Type: s.machine.Type(), Display: s.machine.ProgramName()}
}

// machineEntry is one machine's fields without the surrounding count, for CMD_GET_MACHINE_INFO.
func machineEntry(m MachineInfo) []byte {
	var p buf
	p.byte(m.ID)
	p.byte(byte(m.Type))
	p.str(m.Model)
	p.str(m.CPU)
	p.long(m.ClockHz)
	p.word(m.ListenPort)
	var flags byte
	if m.Listening {
		flags |= 1
	}
	if m.Stopped {
		flags |= 1 << 2
	}
	p.byte(flags)
	p.str(m.Display)
	return p.b
}

// handleGetSymbols answers CMD_GET_SYMBOLS with the bound machine's symbol table: a count then,
// per symbol, address (2), kind (0 label, 1 constant), and the 0-terminated name. A client uses it
// to name addresses without the .sld it may not have. No engine or no symbols: count 0.
func (s *Session) handleGetSymbols(cmd Command) error {
	var p buf
	p.byte(ErrOK)
	if s.machine == nil {
		p.word(0)
		return WriteResponse(s.conn, cmd.Seq, p.b)
	}
	e := s.machine.Engine()
	if e == nil || e.Symbols() == nil {
		p.word(0)
		return WriteResponse(s.conn, cmd.Seq, p.b)
	}
	t := e.Symbols().Table()
	labels := t.Labels()
	constants := t.Constants()
	p.word(uint16(len(labels) + len(constants)))
	for addr, name := range labels {
		p.word(addr)
		p.byte(0) // label
		p.str(name)
	}
	for val, name := range constants {
		p.word(val)
		p.byte(1) // constant
		p.str(name)
	}
	return WriteResponse(s.conn, cmd.Seq, p.b)
}

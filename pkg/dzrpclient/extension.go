// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrpclient

// The DZENRP extension (docs/proposals/dzenrp.md section 2): machine selection and introspection,
// discovered through the CMD_GET_SUPPORTED_COMMANDS bitfield. Every extension response begins with
// an error byte (0 ok, 1 no such machine, 2 extension off) before its body.

// Extension error bytes.
const (
	ExtOK           byte = 0
	ExtNoMachine    byte = 1
	ExtExtensionOff byte = 2
)

// MachineEntry is one machine in CMD_GET_MACHINES / CMD_GET_MACHINE_INFO.
type MachineEntry struct {
	ID         byte
	Type       byte
	Model      string
	CPU        string
	ClockHz    uint32
	ListenPort uint16
	Listening  bool
	Selected   bool
	Stopped    bool
	Display    string
}

// GetMachines lists the running machines via CMD_GET_MACHINES, and subscribes this session to
// NTF_MACHINES_CHANGED. The reply is the error byte, a count, then each machine's entry.
func (c *Client) GetMachines() (byte, []MachineEntry, error) {
	resp, err := c.do(CmdGetMachines, nil)
	if err != nil {
		return 0, nil, err
	}
	r := reader{b: resp}
	errByte := r.byte()
	n := int(r.byte())
	machines := make([]MachineEntry, 0, n)
	for i := 0; i < n; i++ {
		machines = append(machines, readMachineEntry(&r))
	}
	return errByte, machines, r.err
}

// SelectMachine binds this session to a machine by id via CMD_SELECT_MACHINE. The reply is the
// error byte and, on success, the selected machine's type.
func (c *Client) SelectMachine(id byte) (errByte, machineType byte, err error) {
	var p buf
	p.byte(id)
	resp, e := c.do(CmdSelectMachine, p.b)
	if e != nil {
		return 0, 0, e
	}
	r := reader{b: resp}
	errByte = r.byte()
	if errByte == ExtOK {
		machineType = r.byte()
	}
	return errByte, machineType, r.err
}

// MachineInfo is CMD_GET_MACHINE_INFO's reply: the selected machine's entry plus the engine-backed
// counts and timing.
type MachineInfo struct {
	Error           byte
	Machine         MachineEntry
	FrameRateHz     byte
	CyclesPerFrame  uint32
	ROMSize         uint16
	SymbolCount     uint16
	BreakpointCount byte
	WatchpointCount byte
	StopCondCount   byte
	ProgramName     string
}

// GetMachineInfo reads the selected machine's detail via CMD_GET_MACHINE_INFO.
func (c *Client) GetMachineInfo() (MachineInfo, error) {
	resp, err := c.do(CmdGetMachineInfo, nil)
	if err != nil {
		return MachineInfo{}, err
	}
	r := reader{b: resp}
	out := MachineInfo{Error: r.byte()}
	if out.Error != ExtOK {
		return out, r.err
	}
	out.Machine = readMachineEntry(&r)
	out.FrameRateHz = r.byte()
	out.CyclesPerFrame = r.long()
	out.ROMSize = r.word()
	out.SymbolCount = r.word()
	out.BreakpointCount = r.byte()
	out.WatchpointCount = r.byte()
	out.StopCondCount = r.byte()
	out.ProgramName = r.cstr()
	return out, r.err
}

// Symbol is one entry in CMD_GET_SYMBOLS.
type Symbol struct {
	Addr uint16
	Kind byte // 0 label, 1 constant
	Name string
}

// GetSymbols reads the selected machine's symbol table via CMD_GET_SYMBOLS: error byte, count,
// then per symbol addr(2) kind(1) name(0-terminated).
func (c *Client) GetSymbols() (byte, []Symbol, error) {
	resp, err := c.do(CmdGetSymbols, nil)
	if err != nil {
		return 0, nil, err
	}
	r := reader{b: resp}
	errByte := r.byte()
	n := int(r.word())
	syms := make([]Symbol, 0, n)
	for i := 0; i < n; i++ {
		s := Symbol{Addr: r.word(), Kind: r.byte()}
		s.Name = r.cstr()
		syms = append(syms, s)
	}
	return errByte, syms, r.err
}

// readMachineEntry decodes one machine entry: id, type, model string, cpu string, clock (4), listen
// port (2), a flags byte (bit 0 listening, bit 1 selected, bit 2 stopped), and the display name.
func readMachineEntry(r *reader) MachineEntry {
	m := MachineEntry{ID: r.byte(), Type: r.byte()}
	m.Model = r.cstr()
	m.CPU = r.cstr()
	m.ClockHz = r.long()
	m.ListenPort = r.word()
	flags := r.byte()
	m.Listening = flags&1 != 0
	m.Selected = flags&(1<<1) != 0
	m.Stopped = flags&(1<<2) != 0
	m.Display = r.cstr()
	return m
}

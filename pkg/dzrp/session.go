// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp

import (
	"fmt"
	"io"
	"sort"

	"github.com/ha1tch/zenzx/pkg/debug"
)

// Machine is what one DZRP session needs of the machine it is bound to: the handshake pair (Type,
// ProgramName) and, from stage 2, the engine surface the transport drives (registers, memory,
// ports, state). It is a narrow interface so the session can be tested with no emulator (see
// dzrptest and the tests), and so the binding to a real ZenZX machine is one adapter, not spread
// through the session.
type Machine interface {
	// Type is the DZRP machine type (the memory model), never MachineUnknown.
	Type() MachineType
	// ProgramName is what CMD_INIT returns as the responder name, e.g. "ZenZX 0.51.0 (build 1)".
	ProgramName() string

	// --- stage 2: the engine surface the transport drives. Every one of these is a call the HUD
	// debugger makes too (docs/proposals/dzenrp.md section 4); the transport adds no second path.

	// Regs reads the full CPU register snapshot (debug.Regs, which carries the alternate set and
	// IM for the DZRP register blob).
	Regs() debug.Regs
	// SetReg writes one register or pair by the facade's name ("A", "BC", "AF'", "IM", "IXH"...),
	// reporting whether the name was recognised. The transport maps DZRP register numbers onto
	// these names (section 4's 36-entry table).
	SetReg(name string, value uint16) bool
	// ReadMem reads n bytes from a 64K address, wrapping at 0xFFFF as the CPU does.
	ReadMem(addr uint16, n int) []byte
	// WriteMem writes bytes to a 64K address.
	WriteMem(addr uint16, data []byte)
	// ReadPort reads an I/O port (the ULA/AY/paging decode the machine already has).
	ReadPort(port uint16) uint8
	// WritePort writes an I/O port.
	WritePort(port uint16, value uint8)
	// SnapshotBytes returns the machine state as a .zxs byte blob, for CMD_READ_STATE.
	SnapshotBytes() ([]byte, error)
	// RestoreBytes loads machine state from a .zxs byte blob, for CMD_WRITE_STATE.
	RestoreBytes(data []byte) error

	// Engine is the machine's debug engine, which the transport drives for breakpoints,
	// watchpoints and frame-stepped execution (stage 3). It is the same engine the HUD uses, so a
	// client watch shows in the HUD and is saved with the session. May be nil if the machine has
	// no engine yet, in which case the breakpoint/execution commands are no-ops.
	Engine() *debug.Engine
}

// Host is the machine pool a session can list and select among: the DZENRP extension's view of a
// -multi run. A single-machine run has a Host with one machine. Stage 1 does not call it (no
// extension commands are wired yet), but the session holds it so later stages need no new wiring.
type Host interface {
	// Machines lists the running machines, in id order.
	Machines() []MachineInfo
	// Select binds the session to the machine of the given id and returns it, or false if there
	// is no such machine.
	Select(id byte) (Machine, bool)
}

// MachineInfo is one machine's entry in CMD_GET_MACHINES.
type MachineInfo struct {
	ID         byte
	Type       MachineType
	Model      string // "48K", "128K", "+3", "Next", ...
	CPU        string // "Z80", "Z80N"
	ClockHz    uint32
	ListenPort uint16 // 0 = not listening
	Listening  bool
	Stopped    bool
	Display    string // the dock's name, "Machine 2 - 128K"
}

// Session is one DZRP connection: a client (DeZog) on one socket, bound to one machine at a time.
// It reads commands from conn, dispatches them, and writes responses and notifications back.
// extensionsOn says whether the DZENRP commands are advertised and answered (section 2's switch).
type Session struct {
	conn    io.ReadWriter
	host    Host
	machine Machine // the currently bound machine

	extensionsOn bool
	// wantsMachines is set once the client sends CMD_GET_MACHINES, so NTF_MACHINES_CHANGED is
	// sent only to a session that asked (opt-in by use).
	wantsMachines bool

	// bps is the DZRP breakpoint-ID table (breakpoints.go): IDs the engine does not keep, with
	// refcounts and temp flags. Conceptually the machine's, not the session's (section 5 moves it
	// to a per-machine debug state when several sessions can share a machine); for v1's one
	// session per machine it lives here. Lazily created on first use.
	bps *bpTable

	// cont is the run state of an in-flight CMD_CONTINUE (continue.go): nil when the machine is
	// stopped, non-nil with a frame loop while continuing. CMD_PAUSE stops it.
	cont *continuer

	// logger, when non-nil, receives one line per command read and per frame written (wirelog.go).
	logger Logger
}

// NewSession makes a session bound to machine, over conn, with the DZENRP extensions on or off.
// host may be nil for a single-machine run that offers no selection (the extension commands then
// report a one-machine pool built from machine).
func NewSession(conn io.ReadWriter, machine Machine, host Host, extensionsOn bool) *Session {
	s := &Session{conn: conn, machine: machine, host: host, extensionsOn: extensionsOn}
	if defaultLogger != nil {
		s.SetLogger(defaultLogger)
	}
	return s
}

// SetLogger turns on wire logging for this session: every command the client sends and every
// response or notification the server writes is logged through fn (wirelog.go). It wraps the
// session conn so outbound frames are logged without any handler change. Call it before Serve;
// fn nil is a no-op. One session, one logger.
func (s *Session) SetLogger(fn Logger) {
	s.logger = fn
	if fn != nil {
		s.conn = logConn{ReadWriter: s.conn, logger: fn}
	}
}

// Serve reads and dispatches commands until the client closes the connection, CMD_CLOSE arrives,
// or a read error occurs. It returns nil on a clean close and the error otherwise. A malformed
// frame ends the session: DZRP is strictly framed, and a desynchronised stream cannot be trusted.
func (s *Session) Serve() error {
	defer s.endRun()
	for {
		cmd, err := ReadCommand(s.conn)
		if err == ErrClosed {
			return nil
		}
		if err != nil {
			return err
		}
		s.logCommand(cmd)
		done, err := s.dispatch(cmd)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
}

// dispatch handles one command and reports whether the session should end (CMD_CLOSE). Every
// handler writes exactly one response; a handler that cannot (a write error) returns it.
func (s *Session) dispatch(cmd Command) (done bool, err error) {
	switch cmd.ID {
	case CmdInit:
		return false, s.handleInit(cmd)
	case CmdClose:
		return true, WriteResponse(s.conn, cmd.Seq, nil)
	case CmdGetSupportedCommands:
		return false, s.handleSupportedCommands(cmd)
	case CmdLoopback:
		return false, WriteResponse(s.conn, cmd.Seq, cmd.Payload) // echo the data back
	case CmdGetRegisters:
		return false, s.handleGetRegisters(cmd)
	case CmdSetRegister:
		return false, s.handleSetRegister(cmd)
	case CmdReadMem:
		return false, s.handleReadMem(cmd)
	case CmdWriteBank:
		return false, s.handleWriteBank(cmd)
	case CmdSetSlot:
		return false, s.handleSetSlot(cmd)
	case CmdSetBorder:
		return false, s.handleSetBorder(cmd)
	case CmdInterruptOnOff:
		return false, s.handleInterruptOnOff(cmd)
	case CmdReadMemBlocks:
		return false, s.handleReadMemBlocks(cmd)
	case CmdWriteMem:
		return false, s.handleWriteMem(cmd)
	case CmdReadPort:
		return false, s.handleReadPort(cmd)
	case CmdWritePort:
		return false, s.handleWritePort(cmd)
	case CmdReadState:
		return false, s.handleReadState(cmd)
	case CmdWriteState:
		return false, s.handleWriteState(cmd)
	case CmdContinue:
		return false, s.handleContinue(cmd)
	case CmdPause:
		return false, s.handlePause(cmd)
	case CmdAddBreakpoint:
		return false, s.handleAddBreakpoint(cmd)
	case CmdRemoveBreakpoint:
		return false, s.handleRemoveBreakpoint(cmd)
	case CmdAddWatchpoint:
		return false, s.handleAddWatchpoint(cmd)
	case CmdRemoveWatchpoint:
		return false, s.handleRemoveWatchpoint(cmd)
	case CmdGetMachines, CmdSelectMachine, CmdGetMachineInfo, CmdGetSymbols:
		return false, s.handleExtension(cmd)
	default:
		// A command ZenZX does not implement (or has not wired yet): the sequence byte and no
		// payload, so the client is not left waiting. The bitfield is the contract; DeZog never
		// sends what it was told is absent. Later stages replace this with the real handlers.
		return false, WriteResponse(s.conn, cmd.Seq, nil)
	}
}

// handleInit answers CMD_INIT: the error byte (0, or 1 if the client's major is not ours, with
// the version still filled in truthfully so DeZog judges from the bytes), our version, the bound
// machine's type, and our program name. Before replying it clears the session's breakpoints and
// client watchpoints: a client that sends INIT is starting over and re-sends what it wants set,
// and the reference servers clear on INIT the same way.
func (s *Session) handleInit(cmd Command) error {
	if s.machine != nil {
		if e := engineOf(s.machine); e != nil {
			s.table().clearAll(e)
			clearClientWatches(e)
		}
	}
	r := reader{b: cmd.Payload}
	clientMajor := r.byte()
	r.byte() // minor
	r.byte() // patch
	// (the client's program name string follows; not needed)

	errByte := ErrOK
	if clientMajor != VersionMajor {
		errByte = ErrGeneral
	}
	var p buf
	p.byte(errByte)
	p.byte(VersionMajor)
	p.byte(VersionMinor)
	p.byte(VersionPatch)
	p.byte(byte(s.machine.Type()))
	p.str(s.machine.ProgramName())
	return WriteResponse(s.conn, cmd.Seq, p.b)
}

// handleSupportedCommands answers CMD_GET_SUPPORTED_COMMANDS with the bitfield: bit N set means
// command N is supported. Trailing all-zero bytes are omitted. The DZENRP bits (52-55) are set
// only when the extension is on.
func (s *Session) handleSupportedCommands(cmd Command) error {
	var bits [32]byte // bit N -> byte N/8, bit N%8
	set := func(id CmdID) { bits[id/8] |= 1 << (id % 8) }
	for _, id := range s.supportedCommands() {
		set(id)
	}
	// Trim trailing zero bytes.
	n := len(bits)
	for n > 0 && bits[n-1] == 0 {
		n--
	}
	return WriteResponse(s.conn, cmd.Seq, bits[:n])
}

// supportedCommands is the exact v1 set (docs/proposals/dzenrp.md section 6). Later stages extend
// it as handlers land; stage 1 advertises what it actually answers plus what stage 2/3 will, so
// the list is the contract one place. The extension commands are included only when on.
func (s *Session) supportedCommands() []CmdID {
	ids := []CmdID{
		CmdInit, CmdClose, CmdGetSupportedCommands, CmdLoopback,
		CmdGetRegisters, CmdSetRegister, CmdReadMem, CmdReadMemBlocks, CmdWriteMem,
		CmdWriteBank, CmdSetSlot, CmdSetBorder, CmdInterruptOnOff,
		CmdReadPort, CmdWritePort, CmdReadState, CmdWriteState,
		CmdContinue, CmdPause, CmdAddBreakpoint, CmdRemoveBreakpoint,
		CmdAddWatchpoint, CmdRemoveWatchpoint,
	}
	if s.extensionsOn {
		ids = append(ids, CmdGetMachines, CmdSelectMachine, CmdGetMachineInfo, CmdGetSymbols)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// handleExtension answers a DZENRP command, or refuses it with ErrExtensionOff when the extension
// is off. The command bodies land in stage 4; stage 1 wires the switch and the error byte so the
// off path is testable now.
func (s *Session) handleExtension(cmd Command) error {
	if !s.extensionsOn {
		return WriteResponse(s.conn, cmd.Seq, []byte{ErrExtensionOff})
	}
	switch cmd.ID {
	case CmdGetMachines:
		s.wantsMachines = true
		return s.handleGetMachines(cmd)
	case CmdSelectMachine:
		return s.handleSelectMachine(cmd)
	case CmdGetMachineInfo:
		return s.handleGetMachineInfo(cmd)
	case CmdGetSymbols:
		return s.handleGetSymbols(cmd)
	}
	return fmt.Errorf("dzrp: unreachable extension command %d", cmd.ID)
}

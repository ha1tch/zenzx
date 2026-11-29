// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp

import (
	"fmt"

	"github.com/ha1tch/zenzx/pkg/debug"
)

// dzrpWatchGroup is the view group a client-added watchpoint lands in. A DZRP CMD_ADD_WATCHPOINT
// becomes one View per byte here, with a "changes" stop condition, so it (a) shows in the HUD
// watches window like any other watch, (b) stops a run through the same condition path the HUD
// uses, and (c) is carried by the session file (T-114). The group name and the per-byte view name
// prefix let the transport recognise its own watches again -- to map their stop to the DZRP
// watchpoint reason, and to remove them.
const dzrpWatchGroup = "Remote Debugger"

// watchViewName is the per-byte view name for a client watch at an address, e.g. "wp_C000". The
// address is recoverable from the name, and the prefix tells a DZRP watch from a user's view.
func watchViewName(addr uint16) string { return fmt.Sprintf("wp_%04X", addr) }

// engineOf returns the bound machine's debug engine, or nil if it has none. The breakpoint,
// watchpoint and execution handlers are no-ops when it is nil.
func engineOf(m Machine) *debug.Engine {
	if m == nil {
		return nil
	}
	return m.Engine()
}

// The breakpoint and watchpoint commands (docs/proposals/dzenrp.md section 4). The engine keeps
// only a set of 64K breakpoint addresses and per-byte watches; it has no notion of IDs, temp
// flags or conditions. All of that is DZRP's and lives here, in the transport, so the engine and
// the HUD are not burdened with it.
//
// Wire shapes, read from DeZog's dzrptransportremote.ts at HEAD 2026-11:
//   ADD_BREAKPOINT     addr(2 LE) bank(1) condition(0-terminated string)  -> bpId(2 LE)
//   REMOVE_BREAKPOINT  bpId(2 LE)                                         -> empty
//   ADD_WATCHPOINT     addr(2 LE) bank(1) size(2 LE) access(1: b0 r, b1 w) -> empty
//   REMOVE_WATCHPOINT  same payload as ADD                                -> empty
// The condition is always 0-terminated (an empty condition is a lone 0 byte). bank is the long
// address's high byte; it is accepted and, for the stop, echoed back from the live slot map
// (continue.go). The condition is accepted and kept with the entry but not evaluated here: DeZog
// evaluates every breakpoint condition itself on each hit (checkConditionAndLog) and resumes when
// it is false -- the CSpect DeZog plugin does not even read the string. Refusing it with ID 0, as
// v1 did, made DeZog report the breakpoint as failed (dezog-server.md 4.2).

// maxWatchBytes caps a watchpoint range; a larger range is refused (section 4). A range becomes
// one engine watch per byte, so the cap bounds how many that is.
const maxWatchBytes = 256

// bpEntry is one DZRP breakpoint: the 64K address it traps, whether it is temporary (a
// CMD_CONTINUE scratch breakpoint), and the engine address it refers to. Several entries can
// share an address (DeZog does set two at once); the engine breakpoint is dropped only when the
// last entry at that address goes.
type bpEntry struct {
	addr uint16
	temp bool
	cond string // the client's condition text, kept for the record; DeZog evaluates it
}

// bpTable maps DZRP breakpoint IDs to entries, with a reference count per engine address so one
// engine breakpoint backs however many DZRP IDs sit on it. IDs run 1-65535 and freed IDs are
// reused; ID 0 is never handed out (it is DeZog's "no breakpoint available").
type bpTable struct {
	entries map[uint16]bpEntry // id -> entry
	refs    map[uint16]int     // engine address -> how many ids reference it
	nextID  uint16
}

func newBPTable() *bpTable {
	return &bpTable{
		entries: map[uint16]bpEntry{},
		refs:    map[uint16]int{},
		nextID:  0,
	}
}

// allocID returns the next free ID in 1-65535, reusing freed ones. It scans from the last handed
// out, wrapping past 65535 back to 1, so a long-running session that churns breakpoints does not
// run out while fewer than 65535 are live.
func (t *bpTable) allocID() uint16 {
	for i := 0; i < 0xFFFF; i++ {
		t.nextID++
		if t.nextID == 0 {
			t.nextID = 1
		}
		if _, taken := t.entries[t.nextID]; !taken {
			return t.nextID
		}
	}
	return 0 // table full: 65535 live breakpoints, which DeZog will never reach
}

// add inserts a breakpoint at a 64K address, arming the engine breakpoint on the first reference
// to that address, and returns the new ID (0 if the table is full).
func (t *bpTable) add(e *debug.Engine, addr uint16, temp bool) uint16 {
	id := t.allocID()
	if id == 0 {
		return 0
	}
	t.entries[id] = bpEntry{addr: addr, temp: temp}
	if t.refs[addr] == 0 {
		e.AddBreak(addr)
	}
	t.refs[addr]++
	return id
}

// remove drops the breakpoint of the given ID, disarming the engine breakpoint when its last
// reference goes. An unknown ID is a no-op.
func (t *bpTable) remove(e *debug.Engine, id uint16) {
	ent, ok := t.entries[id]
	if !ok {
		return
	}
	delete(t.entries, id)
	t.refs[ent.addr]--
	if t.refs[ent.addr] <= 0 {
		delete(t.refs, ent.addr)
		e.DelBreak(ent.addr)
	}
}

// clearAll removes every breakpoint, permanent and temporary, disarming each engine breakpoint
// the table owns. CMD_INIT calls it: DeZog re-sends its breakpoints after INIT, so a restarted
// session against a machine that kept running must start from an empty table, as the CSpect
// DeZog plugin's INIT does.
func (t *bpTable) clearAll(e *debug.Engine) {
	for id := range t.entries {
		t.remove(e, id)
	}
}

// clearClientWatches removes every view in the client watch group, the watchpoints a previous
// client session added; CMD_INIT calls it with clearAll.
func clearClientWatches(e *debug.Engine) {
	var names []string
	for _, g := range e.ViewGroups() {
		if g.Name == dzrpWatchGroup {
			for _, v := range g.Views {
				names = append(names, v.Name)
			}
			break
		}
	}
	for _, n := range names { // after the walk: RemoveView drops an emptied group from the slice
		e.RemoveView(n)
	}
}

// onlyTemporaryAt reports whether the breakpoints at addr are all temporary (CMD_CONTINUE's
// scratch pair) -- that is, a stop there is a step or range end of the client's, not a
// breakpoint it set.
func (t *bpTable) onlyTemporaryAt(addr uint16) bool {
	seen := false
	for _, ent := range t.entries {
		if ent.addr == addr {
			if !ent.temp {
				return false
			}
			seen = true
		}
	}
	return seen
}

// dropTemps removes every temporary breakpoint (the CMD_CONTINUE scratch pair), disarming any
// engine breakpoint whose last reference was temporary. A permanent breakpoint at the same
// address is untouched. Called when a continue stops.
func (t *bpTable) dropTemps(e *debug.Engine) {
	for id, ent := range t.entries {
		if ent.temp {
			t.remove(e, id)
		}
	}
}

// --- the handlers ------------------------------------------------------------

func (s *Session) table() *bpTable {
	if s.bps == nil {
		s.bps = newBPTable()
	}
	return s.bps
}

// handleAddBreakpoint answers CMD_ADD_BREAKPOINT: addr(2) bank(1) condition(0-terminated). It
// returns the new ID as a 2-byte word, or 0 with no bound machine. The bank byte is read and not
// needed to set the breakpoint (the engine's breakpoints are 64K addresses); the condition is
// kept with the entry and left to DeZog to evaluate.
func (s *Session) handleAddBreakpoint(cmd Command) error {
	r := reader{b: cmd.Payload}
	addr := r.word()
	r.byte() // bank (long address high byte)
	cond := r.cstr()
	var id uint16
	if s.machine != nil {
		if e := engineOf(s.machine); e != nil {
			id = s.table().add(e, addr, false)
			if ent, ok := s.table().entries[id]; ok {
				ent.cond = cond
				s.table().entries[id] = ent
			}
		}
	}
	var p buf
	p.word(id)
	return WriteResponse(s.conn, cmd.Seq, p.b)
}

// handleRemoveBreakpoint answers CMD_REMOVE_BREAKPOINT: a 2-byte ID. The reply is empty.
func (s *Session) handleRemoveBreakpoint(cmd Command) error {
	r := reader{b: cmd.Payload}
	id := r.word()
	if s.machine != nil {
		if e := engineOf(s.machine); e != nil {
			s.table().remove(e, id)
		}
	}
	return WriteResponse(s.conn, cmd.Seq, nil)
}

// handleAddWatchpoint answers CMD_ADD_WATCHPOINT: addr(2) bank(1) size(2) access(1). A write-access
// range becomes one engine watch per byte, capped at maxWatchBytes; a larger range or a read
// access is refused with the watchpoint error byte. The reply is the error byte alone (0 ok).
func (s *Session) handleAddWatchpoint(cmd Command) error {
	r := reader{b: cmd.Payload}
	addr := r.word()
	r.byte() // bank: ignored in v1
	size := r.word()
	access := r.byte()
	errByte := s.applyWatch(addr, size, access, true)
	return WriteResponse(s.conn, cmd.Seq, []byte{errByte})
}

// handleRemoveWatchpoint answers CMD_REMOVE_WATCHPOINT with the same payload, removing the per-byte
// watches of the range. The reply is the error byte alone.
func (s *Session) handleRemoveWatchpoint(cmd Command) error {
	r := reader{b: cmd.Payload}
	addr := r.word()
	r.byte()
	size := r.word()
	access := r.byte()
	errByte := s.applyWatch(addr, size, access, false)
	return WriteResponse(s.conn, cmd.Seq, []byte{errByte})
}

// applyWatch adds or removes the per-byte watches for a DZRP watchpoint range. Each byte becomes a
// View in the DZRP group with a "changes" stop condition, so the watch shows in the HUD and is
// saved with the session, not just a bare engine watch. Read access (bit 0) is refused -- the
// engine watches value changes, i.e. writes -- and a range over maxWatchBytes is refused; both
// with the general error byte.
func (s *Session) applyWatch(addr, size uint16, access byte, add bool) byte {
	if s.machine == nil {
		return ErrNoMachine
	}
	if access&0x01 != 0 { // read access: not supported (the engine watches writes)
		return ErrGeneral
	}
	if int(size) > maxWatchBytes {
		return ErrGeneral
	}
	e := engineOf(s.machine)
	if e == nil {
		return ErrGeneral
	}
	for i := 0; i < int(size); i++ {
		a := uint16((int(addr) + i) & 0xFFFF)
		if add {
			e.SetView(dzrpWatchGroup, debug.View{
				Name: watchViewName(a),
				Addr: a,
				Kind: debug.ViewByte,
				Base: debug.BaseHex,
				Stop: debug.Condition{Cond: debug.StopCond{Op: debug.StopChanges}},
			})
		} else {
			e.RemoveView(watchViewName(a))
		}
	}
	return ErrOK
}

// isDZRPWatchStop reports whether a condition stop came from a client watchpoint (a view in the
// DZRP group), so NTF_PAUSE reports the watchpoint reason rather than the generic condition one.
func isDZRPWatchStop(name string) bool {
	return len(name) > 3 && name[:3] == "wp_"
}

// watchAddrOf recovers the watched address from a DZRP watch view's name (wp_XXXX, the hex address).
// This is the address NTF_PAUSE reports for a watchpoint stop, so DeZog can map it back to the
// label it watched. A name that does not parse yields 0.
func watchAddrOf(name string) uint16 {
	if !isDZRPWatchStop(name) {
		return 0
	}
	var addr uint16
	if _, err := fmt.Sscanf(name[3:], "%04X", &addr); err != nil {
		return 0
	}
	return addr
}

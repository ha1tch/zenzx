// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp

// Slot layouts per machine type, taken verbatim from DeZog's memory models
// (src/remotes/MemoryModel/zxspectrummemorymodels.ts and zxnextmemorymodels.ts, read at HEAD
// 2026-11) -- see docs/proposals/dzenrp.md section 4. CMD_GET_REGISTERS appends one bank number
// per slot in this numbering; long-address stepping in DeZog breaks silently if the slot count
// or numbering is wrong, so these are not guessed from the hardware.
//
// v1 reports the slot layout DeZog's model declares, with each slot's *initial* bank. That is
// exactly right for 16K and 48K (their RAM/ROM banks are fixed) and right for 128K and Next at
// reset. Reporting the live paged-in bank for 128K/Next is a follow-on item: it needs the machine
// to expose its current paging to the transport, filed with the bank-aware-breakpoint work (the
// same long-address gap section 4 defers). Until then a 128K/Next debugged in the 64K view sees
// the initial banks, which DeZog accepts.

// defaultSlots is the initial bank per slot for each machine type, in slot order. The numbers
// are DeZog's bank *indexes* in its model for the type (read from the 3.7.4 bundle's ZX16K, ZX48K,
// ZX128K and ZXNEXT classes, 2026-11-29), not the hardware's RAM page numbers: a 48K's RAM is
// bank index 1 to DeZog whatever page it is on the board.
var defaultSlots = map[MachineType][]uint16{
	MachineZX16K:  {0, 1},                         // ROM (index 0), RAM (index 1)
	MachineZX48K:  {0, 1},                         // ROM (index 0), RAM (index 1)
	MachineZX128K: {8, 5, 2, 0},                   // ROM0 (index 8; ROM1 is 9), RAM5, RAM2, RAM0
	MachineZXNext: {254, 255, 10, 11, 4, 5, 0, 1}, // 254/255 = the two ROM halves, then 8K pages
}

// slotBytes is the slot section of CMD_GET_REGISTERS as DeZog parses it and as the CSpect DeZog
// plugin and dezogif write it: one count byte, then one byte per slot. (dzenrp.md section 4's
// "word count, word per slot" was DeZog's parsed register cache, not the wire.)
func slotBytes(slots []uint16) []byte {
	b := make([]byte, 0, 1+len(slots))
	b = append(b, byte(len(slots)))
	for _, s := range slots {
		b = append(b, byte(s))
	}
	return b
}

// slotIndexFor returns which slot of the type's layout a 64K address falls in: 16K slots on the
// 16K/48K/128K (two, two and four of them), 8K slots on the Next. It never exceeds the layout.
func slotIndexFor(t MachineType, addr uint16, n int) int {
	var i int
	if t == MachineZXNext {
		i = int(addr >> 13)
	} else {
		i = int(addr >> 14)
	}
	if i >= n {
		i = n - 1
	}
	return i
}

// bankByteFor is the bank byte of an NTF_PAUSE for a stop at addr: the bank paged into the slot
// addr falls in, plus one, so that DeZog's long address (addr + bank<<16) matches the one it set
// its breakpoint with. Both reference servers compute it this way at every stop. No machine: 0.
func bankByteFor(m Machine, addr uint16) byte {
	if m == nil {
		return 0
	}
	slots := slotsFor(m.Type(), m)
	if len(slots) == 0 {
		return 0
	}
	return byte(slots[slotIndexFor(m.Type(), addr, len(slots))] + 1)
}

// liveSlots is implemented by a Machine that can report its current paging (128K/Next). When a
// bound machine implements it, GET_REGISTERS uses the live banks instead of the defaults.
type liveSlots interface {
	Slots() []uint16
}

// slotsFor returns the slot/bank list for CMD_GET_REGISTERS: the machine's live paging if it
// reports it, otherwise the type's default layout. An unknown type reports a single 64K slot
// (bank 0), the plainest thing a client can read.
func slotsFor(t MachineType, m Machine) []uint16 {
	if ls, ok := m.(liveSlots); ok {
		if s := ls.Slots(); s != nil {
			return s
		}
	}
	if s, ok := defaultSlots[t]; ok {
		return s
	}
	return []uint16{0}
}

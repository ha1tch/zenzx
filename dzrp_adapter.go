// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"fmt"

	"github.com/ha1tch/zenzx/pkg/debug"
	"github.com/ha1tch/zenzx/pkg/dzrp"
	zxversion "github.com/ha1tch/zenzx/pkg/version"
)

// dzrpMachine adapts a running ZenZX to the dzrp.Machine interface, so the DZRP/DZENRP transport
// drives the same engine, registers, memory, ports and snapshot machinery every other surface
// uses. One per machine; the listener (dzrp_listen.go) binds a session to it.
//
// It carries no state of its own beyond the machine pointer: registers and memory go through the
// shared engine (zx.Engine()), ports through the machine's I/O, and state through the snapshot
// bytes helpers. That keeps a remote client and the HUD acting on one machine, not two views of it.
type dzrpMachine struct{ zx *ZenZX }

// DZRPMachine returns the dzrp.Machine view of this machine, for a listener to bind a session to.
func (zx *ZenZX) DZRPMachine() dzrp.Machine { return dzrpMachine{zx: zx} }

func (m dzrpMachine) Type() dzrp.MachineType {
	switch {
	case m.zx.memory != nil && m.zx.memory.isNext:
		return dzrp.MachineZXNext
	case m.zx.isPlus3 || m.zx.is128K:
		return dzrp.MachineZX128K
	default:
		return dzrp.MachineZX48K
	}
}

func (m dzrpMachine) ProgramName() string {
	return fmt.Sprintf("ZenZX %s (build %d)", zxversion.Version, zxversion.Build)
}

func (m dzrpMachine) Regs() debug.Regs               { return m.zx.Engine().Regs() }
func (m dzrpMachine) SetReg(n string, v uint16) bool { return m.zx.Engine().SetReg(n, v) }
func (m dzrpMachine) ReadMem(a uint16, n int) []byte { return m.zx.Engine().ReadMem(a, n) }
func (m dzrpMachine) WriteMem(a uint16, d []byte)    { m.zx.Engine().WriteMem(a, d) }
func (m dzrpMachine) ReadPort(p uint16) uint8        { return m.zx.io.ReadPort(p) }
func (m dzrpMachine) WritePort(p uint16, v uint8)    { m.zx.io.WritePort(p, v) }
func (m dzrpMachine) SnapshotBytes() ([]byte, error) { return m.zx.SnapshotBytes() }
func (m dzrpMachine) RestoreBytes(d []byte) error    { return m.zx.RestoreBytes(d) }
func (m dzrpMachine) Engine() *debug.Engine          { return m.zx.Engine() }

// Slots is the live paging for CMD_GET_REGISTERS (dzrp_slots.go); nil leaves the model's
// default layout to the session.
func (m dzrpMachine) Slots() []uint16 {
	if m.zx.memory == nil {
		return nil
	}
	return m.zx.memory.Slots()
}

// CyclesPerFrame lets the transport's continue loop run each frame at the machine's real rate
// (69888 on a 48K, 70908 on a 128K/Next), not a fixed default.
func (m dzrpMachine) CyclesPerFrame() int { return m.zx.cyclesPerFrame }

// RunDebugFrame runs the machine's own frame under the engine's gate (debugstop.go): the
// program gets its interrupt, its tape and its screen while a remote debugger has it running,
// and stops where a breakpoint, a watch or a condition says.
func (m dzrpMachine) RunDebugFrame() (debug.StopReason, bool) { return m.zx.RunDebugFrame() }

// SetDebugDriven marks the machine as run by the session's CONTINUE loop, or not (debugstop.go),
// so the window's or the headless program's loop does not run it at the same time.
func (m dzrpMachine) SetDebugDriven(on bool) { m.zx.SetDebugDriven(on) }

// --- dzrp.Loader: DeZog's `load:` of a .sna/.z80/.nex over the wire -------------

// WriteBank stores one of DeZog's 8K pages. RAM page p is the half p%2 of 16K bank p/2, written
// straight into the bank (not through the CPU's write path, which a paged-out bank and the ROM
// window would refuse); pages 254/255 are the halves of ROM 0, the image -rom0 would load. On a
// Next the page is one of its own 8K pages.
func (m dzrpMachine) WriteBank(page byte, data []byte) error {
	mem := m.zx.memory
	if mem == nil {
		return fmt.Errorf("no memory")
	}
	if len(data) != 8192 {
		return fmt.Errorf("bank size incorrect: %d bytes, want 8192", len(data))
	}
	if page == 254 || page == 255 {
		copy(mem.rom[0][int(page-254)*8192:], data)
		return nil
	}
	if mem.isNext {
		for i, b := range data {
			mem.nextPageWrite(page, uint16(i), b)
		}
		return nil
	}
	bank := int(page) / 2
	if bank >= len(mem.ram) {
		return fmt.Errorf("no RAM bank %d on this machine", bank)
	}
	copy(mem.ram[bank][int(page%2)*8192:], data)
	// The classic machines read the screen from a mirror of the screen bank's first 6912 bytes
	// (memory.go, updateScreenBank), which the CPU's write path keeps in step and this direct
	// copy does not: refresh it when the lower half of the screen bank was just written.
	if page%2 == 0 && uint8(bank) == mem.screenBank {
		copy(mem.screen.bitmap[:], mem.ram[bank][0:6144])
		copy(mem.screen.attributes[:], mem.ram[bank][6144:6912])
	}
	return nil
}

// SetSlot pages a bank into one of DeZog's eight 8K slots. A 48K has a fixed layout -- ROM at
// 0-1, bank 5 at 2-3, bank 2 at 4-5, bank 0 at 6-7 -- and accepts exactly that; a 128K pages its
// 0xC000 slots (6-7) through the port 0x7FFD path and selects ROM0/ROM1 at slots 0-1 (255 = the
// ROM, bank 254/255 having been folded by the session); a Next writes its MMU register.
func (m dzrpMachine) SetSlot(slot, bank byte) error {
	mem := m.zx.memory
	if mem == nil || slot > 7 {
		return fmt.Errorf("no such slot")
	}
	if mem.isNext {
		m.zx.io.SetNextRegister(0x50+slot, bank)
		return nil
	}
	fixed := [8]byte{255, 255, 10, 11, 4, 5, 0, 1}
	if !mem.is128K {
		if bank != fixed[slot] {
			return fmt.Errorf("slot %d is fixed to bank %d on this machine", slot, fixed[slot])
		}
		return nil
	}
	switch {
	case slot <= 1 && bank == 255:
		return nil // the ROM; which of ROM0/ROM1 is port 0x7FFD's, which DeZog writes too
	case slot >= 2 && slot <= 5:
		if bank != fixed[slot] {
			return fmt.Errorf("slot %d is fixed to bank %d on a 128K", slot, fixed[slot])
		}
		return nil
	case slot >= 6:
		if int(bank)/2 >= len(mem.ram) {
			return fmt.Errorf("no RAM bank %d", bank/2)
		}
		mem.SetPaging((mem.port7FFD &^ 0x07) | (bank/2)&0x07)
		return nil
	}
	return fmt.Errorf("slot %d bank %d not pageable", slot, bank)
}

// SetInterrupts sets IFF1 and IFF2 together, as INTERRUPT_ON_OFF asks.
func (m dzrpMachine) SetInterrupts(on bool) {
	m.zx.cpu.IFF1 = on
	m.zx.cpu.IFF2 = on
}

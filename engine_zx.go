// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"github.com/ha1tch/zendis/pkg/disasm"
	"github.com/ha1tch/zenzx/pkg/debug"
)

// machineView bridges a machine's DebugView to the engine's debug.MachineView interface. It lives
// here, compiled in every build (GUI and headless), because both the HUD and the DZRP transport
// need the same engine over the same machine. It is a thin shim: it copies the facade's register
// snapshot into the engine's identical Regs shape and maps the string register name onto the
// facade's typed RegName. Nothing here has logic of its own.
//
// (It was hudMachineAdapter in hud_gui.go until stage 4 of the DZENRP work moved engine ownership
// onto the machine, so the HUD and the transport share one engine per machine rather than each
// building its own.)
type machineView struct{ v DebugView }

func (a machineView) Regs() debug.Regs {
	r := a.v.Regs()
	return debug.Regs{
		A: r.A, F: r.F, B: r.B, C: r.C, D: r.D, E: r.E, H: r.H, L: r.L,
		Ap: r.Ap, Fp: r.Fp, Bp: r.Bp, Cp: r.Cp, Dp: r.Dp, Ep: r.Ep, Hp: r.Hp, Lp: r.Lp,
		IXH: r.IXH, IXL: r.IXL, IYH: r.IYH, IYL: r.IYL,
		I: r.I, R: r.R, SP: r.SP, PC: r.PC, WZ: r.WZ,
		IM:   r.IM,
		IFF1: r.IFF1, IFF2: r.IFF2, Halted: r.Halted, Cycles: r.Cycles,
	}
}

func (a machineView) PC() uint16                        { return a.v.PC() }
func (a machineView) SetPC(addr uint16)                 { a.v.SetPC(addr) }
func (a machineView) ReadMem(addr uint16, n int) []byte { return a.v.ReadMem(addr, n) }
func (a machineView) WriteMem(addr uint16, data []byte) { a.v.WriteMem(addr, data) }
func (a machineView) Step() int                         { return a.v.Step() }
func (a machineView) Halted() bool                      { return a.v.Halted() }
func (a machineView) SetReg(name string, v uint16) bool { return a.v.SetReg(RegName(name), v) }

// The machine's paged memory for the engine (pkg/debug pages.go): a 128K's banks and a Next's
// 8K pages, through pagedmem.go's PeekPage and PokePage, whether or not the CPU can see them.

func (a machineView) PageRead(page int, off uint16, n int) []byte {
	b, err := a.v.zx.memory.PeekPage(page, int(off), n)
	if err != nil {
		return nil
	}
	return b
}

func (a machineView) PageWrite(page int, off uint16, data []byte) error {
	return a.v.zx.memory.PokePage(page, int(off), data)
}

func (a machineView) PageInfo() (count, size int, word string) {
	l := a.v.zx.memory.PageLayout()
	if l.Count == 0 {
		return 0, 0, ""
	}
	return l.Count, l.Size, l.pageWord()
}

// debugTargetFor selects the disassembly target for a machine: Z80N for a Next, Z80 otherwise.
func debugTargetFor(zx *ZenZX) disasm.Target {
	if zx != nil && zx.memory != nil && zx.memory.isNext {
		return disasm.TargetZ80N
	}
	return disasm.TargetZ80
}

// Engine returns the machine's one debug engine, building it on first use over the machine's own
// DebugView and symbol table. Every debugger surface -- the HUD, the DZRP/DZENRP transport, a
// script -- shares this one engine, so breakpoints, watches and views are the machine's, not any
// one surface's: a watch a remote client sets through the transport shows in the HUD, and the
// session file (T-114) saves one set.
func (zx *ZenZX) Engine() *debug.Engine {
	if zx.engine == nil {
		zx.engine = debug.NewEngine(machineView{v: zx.Debug()}, zx.Symbols(), debugTargetFor(zx))
	}
	return zx.engine
}

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debug

import (
	"fmt"
	"io"
	"strings"

	"github.com/ha1tch/zendis/pkg/disasm"
	"github.com/ha1tch/zentools/pkg/symfile"
)

// Symbols: the names of a program, read from the symbol files other tools write (a zenas or
// pasmo .sym, a CSpect map, an sjasmplus --sym file, a z88dk .map), through the same
// symfile.Table zendis disassembles with. The engine keeps one table for its machine. With it,
// a disassembly names the addresses it shows (a label line before an instruction that has a
// name, and the name in place of the number where an instruction jumps, calls or reads and
// writes memory), and a surface can take a name where it takes an address (Resolve).

// AddSymbols reads a symbol file and adds its names to the engine's table, the format found
// from the file itself. It returns how many symbols the file had. Names already in the table
// stay: where two files name one address, the first read keeps it.
// AddSymbols reads a symbol file into the machine's shared table. It returns how many symbols
// the file had. (Stage 2 of docs/proposals/debugcore.md removes this; callers move to the
// machine's *Symbols directly.)
func (e *Engine) AddSymbols(r io.Reader) (int, error) { return e.syms.AddFile(r) }

// SetSymbols with nil forgets the machine's symbols (the sym - command). A non-nil table is
// adopted whole, replacing what was there. (Stage 2 removes this.)
func (e *Engine) SetSymbols(t *symfile.Table) {
	if t == nil {
		e.syms.Forget()
		return
	}
	e.syms.table = t
	e.syms.reindex()
}

// Symbols is the machine's shared symbol set.
func (e *Engine) Symbols() *Symbols { return e.syms }

// SymbolCount is how many names the machine has.
func (e *Engine) SymbolCount() int { return e.syms.Len() }

// Resolve is the address of a name, as written or in any case; false when not known.
func (e *Engine) Resolve(name string) (uint16, bool) { return e.syms.Resolve(name) }

// Label is the name of an address in the program, if it has one.
func (e *Engine) Label(addr uint16) (string, bool) { return e.syms.Label(addr) }

// SetTarget chooses the instruction set a disassembly is decoded in: the Z80's, or the Z80N's
// of a Spectrum Next. A surface whose machine can become another model sets it before it
// disassembles.
func (e *Engine) SetTarget(tgt disasm.Target) { e.tgt = tgt }

// namedOperands is an instruction's operands with the names the table has for them: the target
// of a jump or call (a label, or a constant of that value, as zendis names a ROM routine), and
// an address an instruction reads or writes, "(0xNNNN)", where it has a label. A number that is
// only a value (LD HL,0x4000) is left as it is: nothing says it is an address.
func (e *Engine) namedOperands(ins *disasm.Instruction) string {
	ops := ins.Operands
	if e.syms == nil || ops == "" {
		return ops
	}
	if t, ok := ins.BranchTarget(); ok {
		if name, named := e.syms.Name(t); named {
			return strings.Replace(ops, fmt.Sprintf("0x%04X", t), name, 1)
		}
		return ops
	}
	open := strings.Index(ops, "(0x")
	if open < 0 || len(ops) < open+8 || ops[open+7] != ')' {
		return ops
	}
	var addr uint16
	if _, err := fmt.Sscanf(ops[open+1:open+7], "0x%04X", &addr); err != nil {
		return ops
	}
	if name, named := e.syms.Label(addr); named {
		return ops[:open+1] + name + ops[open+7:]
	}
	return ops
}

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debug

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/ha1tch/zentools/pkg/symfile"
)

// The shared core under every debugger surface (the HUD, the zendbg CLI, zenscript, a remote
// transport): one address reader, one symbol table per machine, one operand resolver. See
// docs/proposals/debugcore.md.

// ParseAddr reads an address or a value: $hhhh or 0xhhhh is hexadecimal, #ddd is decimal, %bbbb
// is binary, and a bare token is hexadecimal (the ZX convention). A value over 0xFFFF is an
// error, not truncated. Symbol resolution is layered above this by Operand.
func ParseAddr(s string) (uint16, error) {
	s = strings.TrimSpace(s)
	base := 16
	digits := s
	switch {
	case strings.HasPrefix(s, "$"):
		base, digits = 16, s[1:]
	case strings.HasPrefix(s, "0x"), strings.HasPrefix(s, "0X"):
		base, digits = 16, s[2:]
	case strings.HasPrefix(s, "#"):
		base, digits = 10, s[1:]
	case strings.HasPrefix(s, "%"):
		base, digits = 2, s[1:]
	}
	v, err := strconv.ParseUint(digits, base, 32)
	if err != nil {
		return 0, fmt.Errorf("address %q: not a base-%d number", s, base)
	}
	if v > 0xFFFF {
		return 0, fmt.Errorf("address 0x%X exceeds the 64K address space", v)
	}
	return uint16(v), nil
}

// Symbols is the names of a program, owned by the machine and shared by every debugger surface
// over it. It wraps the symfile.Table that zendis disassembles with (the multi-format reader:
// zenas, pasmo, a CSpect map, sjasmplus, z88dk), and adds the by-name index for resolving a name
// to its address, which symfile.Table itself does not keep (it looks up by address only).
//
// Version changes whenever the table does (AddFile, Forget), so a surface holding views made by
// name can tell, on its next use, that it must re-resolve them without a listener list.
type Symbols struct {
	table   *symfile.Table
	byName  map[string]uint16
	byLower map[string]uint16
	version uint64
}

// NewSymbols makes an empty symbol set.
func NewSymbols() *Symbols {
	return &Symbols{table: symfile.NewTable(), byName: map[string]uint16{}, byLower: map[string]uint16{}}
}

// AddFile reads a symbol file and adds its names, the format found from the file itself. Names
// already present stay: where two files name one address, the first read keeps it (symfile's own
// rule). It returns how many symbols the file had, and bumps Version.
func (s *Symbols) AddFile(r io.Reader) (int, error) {
	n, err := s.table.AddFile(r, symfile.FormatAuto)
	if err != nil {
		return 0, err
	}
	s.reindex()
	return n, nil
}

// Forget empties the table (the sym - command), and bumps Version.
func (s *Symbols) Forget() {
	s.table = symfile.NewTable()
	s.reindex()
}

// reindex rebuilds the by-name maps from the table and bumps the version. Constants first, so a
// label of the same name is the one kept (as symbols.go had it).
func (s *Symbols) reindex() {
	s.byName, s.byLower = map[string]uint16{}, map[string]uint16{}
	for _, m := range []map[uint16]string{s.table.Constants(), s.table.Labels()} {
		for addr, name := range m {
			s.byName[name] = addr
			s.byLower[strings.ToLower(name)] = addr
		}
	}
	s.version++
}

// Resolve is the address of a name: as it is written, or failing that whatever the case of its
// letters. The second return is false when the name is not known.
func (s *Symbols) Resolve(name string) (uint16, bool) {
	if addr, ok := s.byName[name]; ok {
		return addr, true
	}
	addr, ok := s.byLower[strings.ToLower(name)]
	return addr, ok
}

// Label is the name of an address in the program, if it has one.
func (s *Symbols) Label(addr uint16) (string, bool) { return s.table.Label(addr) }

// Name is the label or constant name of an address, for naming a disassembly's operands.
func (s *Symbols) Name(addr uint16) (string, bool) { return s.table.Name(addr) }

// Table is the underlying symfile.Table, for a disassembly (namedOperands) and for saving a
// session (T-114).
func (s *Symbols) Table() *symfile.Table { return s.table }

// Len is how many names there are.
func (s *Symbols) Len() int { return s.table.Len() }

// Version changes on every AddFile and Forget, so a surface can tell its table moved.
func (s *Symbols) Version() uint64 { return s.version }

// nameStart says whether c can begin a symbol's name.
func nameStart(c byte) bool {
	return c == '_' || c == '.' || c == '@' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

// SyncSymbols re-resolves views made from a symbol against the machine's table when the table
// has changed since the engine last looked (its Version moved). A view whose symbol now has a
// different address follows it; a view whose symbol the table no longer has keeps its saved
// address. It reports how many followed (moved) and how many lost their symbol (orphaned). It is
// idempotent: with the version unchanged it does nothing and returns 0, 0. The engine calls it
// at the head of each run and poll and before formatting, so no surface sees a stale address; a
// surface whose sym changed the table calls it too, to report the moves at once.
func (e *Engine) SyncSymbols() (moved, orphaned int) {
	if e.symVersion == e.syms.Version() {
		return 0, 0
	}
	e.symVersion = e.syms.Version()
	for _, g := range e.views {
		for i := range g.Views {
			v := &g.Views[i]
			if v.Symbol == "" {
				continue
			}
			if addr, ok := e.syms.Resolve(v.Symbol); ok {
				if addr != v.Addr {
					v.Addr = addr
					moved++
				}
			} else {
				orphaned++
			}
		}
	}
	return moved, orphaned
}

// ResolveOperand reads one operand token into an address against a symbol set: a name the set
// knows, else a literal via ParseAddr. The caller strips its own punctuation (-, (...), ..)
// from tok before asking, so ResolveOperand sees a bare name or number. A token that starts
// like a name but is not a known symbol falls through to ParseAddr, which fails if it is not
// also a number -- so a symbol called face is that symbol, and $face or 0xface is the address.
// It is the one resolver the HUD, zendbg and zenscript all use.
func ResolveOperand(syms *Symbols, tok string) (uint16, error) {
	if syms != nil && tok != "" && nameStart(tok[0]) {
		if addr, ok := syms.Resolve(tok); ok {
			return addr, nil
		}
	}
	return ParseAddr(tok)
}

// Operand is ResolveOperand against the engine's machine's symbols.
func (e *Engine) Operand(tok string) (uint16, error) { return ResolveOperand(e.syms, tok) }

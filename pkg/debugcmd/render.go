// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debugcmd

import (
	"fmt"
	"strings"

	"github.com/ha1tch/zenzx/pkg/debug"
)

// RenderRegs formats a register dump in the fixed two-line form.
func RenderRegs(r debug.Regs) string {
	var b strings.Builder
	fmt.Fprintf(&b, " PC=%04X  SP=%04X  AF=%04X  BC=%04X  DE=%04X  HL=%04X\n",
		r.PC, r.SP, r.AF(), r.BC(), r.DE(), r.HL())
	fmt.Fprintf(&b, " IX=%04X  IY=%04X  IR=%04X  F=%s  (%s)  cyc=%d",
		r.IX(), r.IY(), r.IR(), r.FlagString(), r.IMString(), r.Cycles)
	return b.String()
}

// RenderDisasm formats a run of instructions: address, raw bytes, mnemonic
// and operands, aligned. An instruction whose address has a name has the name
// on a line of its own before it, as a label is written in a listing.
func RenderDisasm(ins []debug.Instruction) string { return RenderDisasmPaged(debug.NoPage, ins) }

// RenderDisasmPaged is RenderDisasm with the page in front of each address when the code is
// read from a RAM page.
func RenderDisasmPaged(page int, ins []debug.Instruction) string {
	var b strings.Builder
	for i, in := range ins {
		if i > 0 {
			b.WriteByte('\n')
		}
		if in.Label != "" {
			fmt.Fprintf(&b, " %s:\n", in.Label)
		}
		raw := make([]string, 0, len(in.Bytes))
		for _, by := range in.Bytes {
			raw = append(raw, fmt.Sprintf("%02X", by))
		}
		bytesCol := strings.Join(raw, " ")
		text := in.Mnemonic
		if in.Operands != "" {
			text += " " + in.Operands
		}
		fmt.Fprintf(&b, " %s  %-11s  %s", debug.FormatPagedAddr(page, in.Addr), bytesCol, text)
	}
	return b.String()
}

// RenderMem formats a hex+ASCII memory dump, 8 bytes a row, from base.
func RenderMem(base uint16, data []byte) string { return RenderMemPaged(debug.NoPage, base, data) }

// RenderMemPaged is RenderMem with the page in front of each row's address (3:0100) when the
// dump is of a RAM page.
func RenderMemPaged(page int, base uint16, data []byte) string {
	var b strings.Builder
	for off := 0; off < len(data); off += 8 {
		end := off + 8
		if end > len(data) {
			end = len(data)
		}
		row := data[off:end]
		var hex strings.Builder
		var asc strings.Builder
		for i := 0; i < 8; i++ {
			if i < len(row) {
				fmt.Fprintf(&hex, "%02X ", row[i])
				c := row[i]
				if c >= 0x20 && c < 0x7F {
					asc.WriteByte(c)
				} else {
					asc.WriteByte('.')
				}
			} else {
				hex.WriteString("   ")
				asc.WriteByte(' ')
			}
		}
		if off > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, " %s  %s %s", debug.FormatPagedAddr(page, base+uint16(off)), hex.String(), asc.String())
	}
	return b.String()
}

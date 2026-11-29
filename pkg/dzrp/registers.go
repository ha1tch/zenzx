// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp

import "github.com/ha1tch/zenzx/pkg/debug"

// The register commands (docs/proposals/dzenrp.md section 4). The numbering is DeZog's Z80_REG
// enum, read from its source, not invented here: CMD_GET_REGISTERS returns a little-endian uint16
// array indexed by that enum for slots 0-13, then a word slot-count and one word per slot;
// CMD_SET_REGISTER takes a register number (the same enum) and a 16-bit value.

// DZRP register numbers (Z80_REG). The word registers come first (0-13), then the single bytes
// (14-35). IR (12) is read-only in the GET blob; I and R are set individually (35, 34).
const (
	regPC byte = iota
	regSP
	regAF
	regBC
	regDE
	regHL
	regIX
	regIY
	regAFp
	regBCp
	regDEp
	regHLp
	regIR
	regIM

	regF
	regA
	regC
	regB
	regE
	regD
	regL
	regH
	regIXL
	regIXH
	regIYL
	regIYH
	regFp
	regAp
	regCp
	regBp
	regEp
	regDp
	regLp
	regHp
	regR
	regI
)

// setRegName maps each DZRP register number onto the facade's SetReg name. IR (12) has no entry:
// it is read-only in the register blob, and I and R are set by their own numbers. A number with
// no entry is refused.
var setRegName = map[byte]string{
	regPC: "PC", regSP: "SP",
	regAF: "AF", regBC: "BC", regDE: "DE", regHL: "HL",
	regIX: "IX", regIY: "IY",
	regAFp: "AF'", regBCp: "BC'", regDEp: "DE'", regHLp: "HL'",
	regIM: "IM",
	regF:  "F", regA: "A", regC: "C", regB: "B",
	regE: "E", regD: "D", regL: "L", regH: "H",
	regIXL: "IXL", regIXH: "IXH", regIYL: "IYL", regIYH: "IYH",
	regFp: "F'", regAp: "A'", regCp: "C'", regBp: "B'",
	regEp: "E'", regDp: "D'", regLp: "L'", regHp: "H'",
	regR: "R", regI: "I",
}

// registerBlob builds the CMD_GET_REGISTERS response body as DeZog's decoder reads it: the 12
// register pairs as words, then bytes R, I, IM and a reserved 0 (the IR and IM words land exactly
// so), then a slot-count byte and one byte per slot. slots is the paged-in bank per slot in
// DeZog's numbering for the machine type (slots.go).
func registerBlob(r debug.Regs, slots []uint16) []byte {
	var p buf
	p.word(r.PC)
	p.word(r.SP)
	p.word(r.AF())
	p.word(r.BC())
	p.word(r.DE())
	p.word(r.HL())
	p.word(r.IX())
	p.word(r.IY())
	p.word(r.AFp())
	p.word(r.BCp())
	p.word(r.DEp())
	p.word(r.HLp())
	p.word(r.IR())
	p.word(uint16(r.IM))
	p.bytes(slotBytes(slots))
	return p.b
}

// handleGetRegisters answers CMD_GET_REGISTERS with the register blob for the bound machine. No
// machine bound (single-machine run that never selected): the no-machine error byte, so the
// client is not left waiting. (GET_REGISTERS is a plain DZRP command, so its reply is the body
// alone; the no-machine case still needs an answer, and an empty body is the least-surprising
// one. A real run always has a machine bound by the time DeZog reads registers.)
func (s *Session) handleGetRegisters(cmd Command) error {
	if s.machine == nil {
		return WriteResponse(s.conn, cmd.Seq, nil)
	}
	slots := slotsFor(s.machine.Type(), s.machine)
	body := registerBlob(s.machine.Regs(), slots)
	return WriteResponse(s.conn, cmd.Seq, body)
}

// handleSetRegister sets one register from CMD_SET_REGISTER: a register number (1 byte) and a
// 16-bit value. The reply is empty (DZRP acknowledges with the sequence byte alone). An unknown
// number or no bound machine is a no-op acknowledged the same way, as DeZog expects.
func (s *Session) handleSetRegister(cmd Command) error {
	r := reader{b: cmd.Payload}
	regNum := r.byte()
	value := r.word()
	if s.machine != nil {
		if name, ok := setRegName[regNum]; ok {
			s.machine.SetReg(name, value)
		}
	}
	return WriteResponse(s.conn, cmd.Seq, nil)
}

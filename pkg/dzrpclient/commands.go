// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrpclient

import (
	"bytes"
	"fmt"
)

// The DZRP command methods, each encoding its request and decoding its response exactly as DeZog's
// own client does (wire shapes read from its source). Multi-byte values are little-endian.

// --- handshake ---------------------------------------------------------------

// InitResult is CMD_INIT's reply: the server's error byte, its DZRP version, its machine type, and
// its program name.
type InitResult struct {
	Error       byte
	Version     [3]byte // major, minor, patch
	MachineType byte
	ProgramName string
}

// Init performs CMD_INIT with the client's own DZRP version and name. DeZog sends its version so
// the server can refuse an incompatible major; the server replies with its own.
func (c *Client) Init(major, minor, patch byte, name string) (InitResult, error) {
	var p buf
	p.byte(major)
	p.byte(minor)
	p.byte(patch)
	p.str(name)
	resp, err := c.do(CmdInit, p.b)
	if err != nil {
		return InitResult{}, err
	}
	r := reader{b: resp}
	out := InitResult{Error: r.byte()}
	out.Version = [3]byte{r.byte(), r.byte(), r.byte()}
	out.MachineType = r.byte()
	out.ProgramName = r.cstr()
	return out, r.err
}

// Close sends CMD_CLOSE, ending the session on the server.
func (c *Client) CloseSession() error {
	_, err := c.do(CmdClose, nil)
	return err
}

// SupportedCommands sends CMD_GET_SUPPORTED_COMMANDS and returns the set of command ids the server
// advertises. The payload is a bitfield: bit (id) set means the command is supported.
func (c *Client) SupportedCommands() (map[CmdID]bool, error) {
	resp, err := c.do(CmdGetSupportedCommands, nil)
	if err != nil {
		return nil, err
	}
	out := map[CmdID]bool{}
	for byteIdx, b := range resp {
		for bit := 0; bit < 8; bit++ {
			if b&(1<<bit) != 0 {
				out[CmdID(byteIdx*8+bit)] = true
			}
		}
	}
	return out, nil
}

// Loopback sends CMD_LOOPBACK and returns the echoed data.
func (c *Client) Loopback(data []byte) ([]byte, error) { return c.do(CmdLoopback, data) }

// --- registers ---------------------------------------------------------------

// Registers is the decoded CMD_GET_REGISTERS blob: the 14 register words in Z80_REG order plus the
// slot/bank list.
type Registers struct {
	PC, SP         uint16
	AF, BC, DE, HL uint16
	IX, IY         uint16
	AF2, BC2, DE2  uint16
	HL2            uint16
	IR             uint16 // (I<<8)|R
	IM             uint16
	Slots          []uint16
}

// GetRegisters reads the register blob and decodes it: 12 register pairs as little-endian words,
// then bytes R, I, IM and a reserved 0 (read here as the IR and IM words, which is the same
// bytes), then a slot-count byte and one byte per slot -- the layout DeZog reads and the CSpect
// DeZog plugin and dezogif write.
func (c *Client) GetRegisters() (Registers, error) {
	resp, err := c.do(CmdGetRegisters, nil)
	if err != nil {
		return Registers{}, err
	}
	r := reader{b: resp}
	out := Registers{
		PC: r.word(), SP: r.word(),
		AF: r.word(), BC: r.word(), DE: r.word(), HL: r.word(),
		IX: r.word(), IY: r.word(),
		AF2: r.word(), BC2: r.word(), DE2: r.word(), HL2: r.word(),
		IR: r.word(), IM: r.word(),
	}
	n := int(r.byte())
	for i := 0; i < n; i++ {
		out.Slots = append(out.Slots, uint16(r.byte()))
	}
	return out, r.err
}

// DZRP SET_REGISTER numbers (the Z80_REG enum), for SetRegister.
const (
	RegPC byte = iota
	RegSP
	RegAF
	RegBC
	RegDE
	RegHL
	RegIX
	RegIY
	RegAF2
	RegBC2
	RegDE2
	RegHL2
	RegIR
	RegIM
	RegF
	RegA
	RegC
	RegB
	RegE
	RegD
	RegL
	RegH
	RegIXL
	RegIXH
	RegIYL
	RegIYH
	RegF2
	RegA2
	RegC2
	RegB2
	RegE2
	RegD2
	RegL2
	RegH2
	RegR
	RegI
)

// SetRegister sends CMD_SET_REGISTER: a register number and a 16-bit value.
func (c *Client) SetRegister(reg byte, value uint16) error {
	var p buf
	p.byte(reg)
	p.word(value)
	_, err := c.do(CmdSetRegister, p.b)
	return err
}

// --- memory and ports ---------------------------------------------------------

// ReadMem reads size bytes from a 64K address via CMD_READ_MEM_BLOCKS (a single block). The
// request is a 4-byte response-length header then addr(2) size(2); the reply is the bytes.
func (c *Client) ReadMem(addr, size uint16) ([]byte, error) {
	// CMD_READ_MEM (command 8), the memory read DeZog's socket remotes send (read from DeZog's
	// source: sendDzrpCmd(8, [0, addrLo, addrHi, sizeLo, sizeHi]); the response is the bytes). This
	// is what a real DeZog uses for its disassembly and memory views, so the client matches it.
	var p buf
	p.byte(0) // reserved
	p.word(addr)
	p.word(size)
	return c.do(CmdReadMem, p.b)
}

// ReadMemBlocks reads via CMD_READ_MEM_BLOCKS (command 28), a newer multi-block read some tools use.
// The payload is a response-length DWORD (the server ignores it) then addr(2)/size(2) blocks; the
// response is the concatenated bytes. Kept distinct from ReadMem, which mirrors stock DeZog.
func (c *Client) ReadMemBlocks(addr, size uint16) ([]byte, error) {
	var p buf
	p.long(uint32(size) + 1)
	p.word(addr)
	p.word(size)
	return c.do(CmdReadMemBlocks, p.b)
}

// WriteMem writes bytes to a 64K address via CMD_WRITE_MEM: a reserved byte, addr(2), the data.
func (c *Client) WriteMem(addr uint16, data []byte) error {
	var p buf
	p.byte(0)
	p.word(addr)
	p.bytes(data)
	_, err := c.do(CmdWriteMem, p.b)
	return err
}

// ReadPort reads an I/O port via CMD_READ_PORT: port(2) in, one byte out.
func (c *Client) ReadPort(port uint16) (byte, error) {
	var p buf
	p.word(port)
	resp, err := c.do(CmdReadPort, p.b)
	if err != nil {
		return 0, err
	}
	if len(resp) < 1 {
		return 0, fmt.Errorf("dzrpclient: READ_PORT returned no value")
	}
	return resp[0], nil
}

// WritePort writes an I/O port via CMD_WRITE_PORT: port(2) value(1).
func (c *Client) WritePort(port uint16, value byte) error {
	var p buf
	p.word(port)
	p.byte(value)
	_, err := c.do(CmdWritePort, p.b)
	return err
}

// --- state --------------------------------------------------------------------

// ReadState reads the whole machine state via CMD_READ_STATE (an opaque blob).
func (c *Client) ReadState() ([]byte, error) { return c.do(CmdReadState, nil) }

// WriteState restores machine state from a blob ReadState produced.
func (c *Client) WriteState(blob []byte) error {
	_, err := c.do(CmdWriteState, blob)
	return err
}

// --- breakpoints and watchpoints ----------------------------------------------

// AddBreakpoint sets a breakpoint via CMD_ADD_BREAKPOINT: addr(2) bank(1) condition(0-terminated),
// returning the breakpoint id (0 means refused, e.g. a condition the server will not take).
func (c *Client) AddBreakpoint(addr uint16, condition string) (uint16, error) {
	var p buf
	p.word(addr)
	p.byte(0) // bank (long-address high byte)
	p.str(condition)
	resp, err := c.do(CmdAddBreakpoint, p.b)
	if err != nil {
		return 0, err
	}
	r := reader{b: resp}
	return r.word(), r.err
}

// RemoveBreakpoint clears a breakpoint by id via CMD_REMOVE_BREAKPOINT.
func (c *Client) RemoveBreakpoint(id uint16) error {
	var p buf
	p.word(id)
	_, err := c.do(CmdRemoveBreakpoint, p.b)
	return err
}

// Watch access bits for AddWatchpoint.
const (
	WatchRead  byte = 0x01
	WatchWrite byte = 0x02
)

// AddWatchpoint sets a watchpoint via CMD_ADD_WATCHPOINT: addr(2) bank(1) size(2) access(1). It
// returns the server's error byte (0 ok).
func (c *Client) AddWatchpoint(addr, size uint16, access byte) (byte, error) {
	return c.watchpoint(CmdAddWatchpoint, addr, size, access)
}

// RemoveWatchpoint clears a watchpoint over the same range via CMD_REMOVE_WATCHPOINT.
func (c *Client) RemoveWatchpoint(addr, size uint16, access byte) (byte, error) {
	return c.watchpoint(CmdRemoveWatchpoint, addr, size, access)
}

func (c *Client) watchpoint(cmd CmdID, addr, size uint16, access byte) (byte, error) {
	var p buf
	p.word(addr)
	p.byte(0) // bank
	p.word(size)
	p.byte(access)
	resp, err := c.do(cmd, p.b)
	if err != nil {
		return 0, err
	}
	if len(resp) < 1 {
		return 0, nil
	}
	return resp[0], nil
}

// SetBreakpoints sets the simple-mode breakpoint list via CMD_SET_BREAKPOINTS: a long address (3
// bytes) per breakpoint; the reply is one opcode byte per breakpoint (the byte the server replaced
// with its trap). Returns those opcodes.
func (c *Client) SetBreakpoints(addrs []uint32) ([]byte, error) {
	var p buf
	for _, a := range addrs {
		p.byte(byte(a))
		p.byte(byte(a >> 8))
		p.byte(byte(a >> 16))
	}
	return c.do(CmdSetBreakpoints, p.b)
}

// RestoreMem restores bytes the simple-mode breakpoints had displaced via CMD_RESTORE_MEM: per
// element a long address (3 bytes) and the byte to restore.
func (c *Client) RestoreMem(elems []struct {
	Addr  uint32
	Value byte
}) error {
	var p buf
	for _, e := range elems {
		p.byte(byte(e.Addr))
		p.byte(byte(e.Addr >> 8))
		p.byte(byte(e.Addr >> 16))
		p.byte(e.Value)
	}
	_, err := c.do(CmdRestoreMem, p.b)
	return err
}

// EnableBreakOnInterrupt toggles break-on-interrupt via CMD_ENABLE_BREAK_ON_INTERRUPT.
func (c *Client) EnableBreakOnInterrupt(on bool) error {
	var p buf
	if on {
		p.byte(1)
	} else {
		p.byte(0)
	}
	_, err := c.do(CmdEnableBreakOnInt, p.b)
	return err
}

// --- execution ----------------------------------------------------------------

// AlternateCommand rides on CMD_CONTINUE: a plain continue, a step-over, or a step-out.
const (
	AltContinue byte = 0
	AltStepOver byte = 1
	AltStepOut  byte = 2
)

// Continue sends CMD_CONTINUE with up to two optional temporary breakpoints and an alternate
// command. It returns at once (the stop arrives later as NTF_PAUSE; use WaitPause). bp1/bp2 of 0
// mean no temporary breakpoint there.
func (c *Client) Continue(bp1, bp2 uint16, alt byte) error {
	var p buf
	en := func(a uint16) byte {
		if a != 0 {
			return 1
		}
		return 0
	}
	p.byte(en(bp1))
	p.word(bp1)
	p.byte(en(bp2))
	p.word(bp2)
	p.byte(alt)
	p.byte(0)
	p.byte(0)
	p.byte(0)
	p.byte(0)
	_, err := c.do(CmdContinue, p.b)
	return err
}

// Pause sends CMD_PAUSE, stopping a running machine. The stop arrives as NTF_PAUSE.
func (c *Client) Pause() error {
	_, err := c.do(CmdPause, nil)
	return err
}

// InterruptOnOff enables or disables the machine's interrupts via CMD_INTERRUPT_ON_OFF.
func (c *Client) InterruptOnOff(on bool) error {
	var p buf
	if on {
		p.byte(1)
	} else {
		p.byte(0)
	}
	_, err := c.do(CmdInterruptOnOff, p.b)
	return err
}

// ExecResult is CMD_EXEC_ASM's reply: an error byte and the registers after the injected code ran.
type ExecResult struct {
	Error      byte
	A, F       byte
	BC, DE, HL uint16
}

// ExecAsm injects a short code sequence and runs it via CMD_EXEC_ASM: a context byte (0 debugger)
// then the opcode bytes.
func (c *Client) ExecAsm(code []byte) (ExecResult, error) {
	var p buf
	p.byte(0) // debugger context
	p.bytes(code)
	resp, err := c.do(CmdExecAsm, p.b)
	if err != nil {
		return ExecResult{}, err
	}
	r := reader{b: resp}
	out := ExecResult{Error: r.byte(), F: r.byte(), A: r.byte()}
	out.BC = r.word()
	out.DE = r.word()
	out.HL = r.word()
	return out, r.err
}

// --- The loader commands (DeZog's `load:`): banks, slots, border ---------------

// WriteBank stores 8192 bytes as DeZog's 8K page via CMD_WRITE_BANK: page(1) data(8192). The
// reply is an error byte and a 0-terminated text; a non-zero error comes back as an error with
// that text. RAM page p is 16K bank p/2, half p%2; 254/255 are the ROM halves.
func (c *Client) WriteBank(page byte, data []byte) error {
	var p buf
	p.byte(page)
	p.bytes(data)
	resp, err := c.do(CmdWriteBank, p.b)
	if err != nil {
		return err
	}
	if len(resp) >= 1 && resp[0] != 0 {
		text := ""
		if i := bytes.IndexByte(resp[1:], 0); i >= 0 {
			text = string(resp[1 : 1+i])
		}
		return fmt.Errorf("WRITE_BANK page %d: error %d %q", page, resp[0], text)
	}
	return nil
}

// SetBorder sets the border colour via CMD_SET_BORDER: colour(1); empty reply.
func (c *Client) SetBorder(colour byte) error {
	_, err := c.do(CmdSetBorder, []byte{colour})
	return err
}

// --- Next-specific: slots, NextReg, bank memory, sprites ----------------------

// SetSlot pages a bank into a slot via CMD_SET_SLOT: slot(1) bank(1); returns the error byte.
func (c *Client) SetSlot(slot, bank byte) (byte, error) {
	var p buf
	p.byte(slot)
	p.byte(bank)
	resp, err := c.do(CmdSetSlot, p.b)
	if err != nil {
		return 0, err
	}
	if len(resp) < 1 {
		return 0, nil
	}
	return resp[0], nil
}

// GetNextReg reads a Next register via CMD_GET_NEXTREG: register(1) in, value(1) out.
func (c *Client) GetNextReg(reg byte) (byte, error) {
	var p buf
	p.byte(reg)
	resp, err := c.do(CmdGetNextReg, p.b)
	if err != nil {
		return 0, err
	}
	if len(resp) < 1 {
		return 0, fmt.Errorf("dzrpclient: GET_NEXTREG returned no value")
	}
	return resp[0], nil
}

// SetNextRegs writes Next registers via CMD_SET_NEXTREGS: a flat list of register,value pairs.
func (c *Client) SetNextRegs(pairs [][2]byte) error {
	var p buf
	for _, rv := range pairs {
		p.byte(rv[0])
		p.byte(rv[1])
	}
	_, err := c.do(CmdSetNextRegs, p.b)
	return err
}

// ReadBankMem reads from a specific bank via CMD_READ_BANK_MEM: bank(1) offset(2) size(2).
func (c *Client) ReadBankMem(bank byte, offset, size uint16) ([]byte, error) {
	var p buf
	p.byte(bank)
	p.word(offset)
	p.word(size)
	return c.do(CmdReadBankMem, p.b)
}

// WriteBankMem writes to a specific bank via CMD_WRITE_BANK_MEM: bank(1) offset(2) data.
func (c *Client) WriteBankMem(bank byte, offset uint16, data []byte) error {
	var p buf
	p.byte(bank)
	p.word(offset)
	p.bytes(data)
	_, err := c.do(CmdWriteBankMem, p.b)
	return err
}

// GetSprites reads count sprite attribute blocks (5 bytes each) from index via CMD_GET_SPRITES.
func (c *Client) GetSprites(index, count byte) ([][]byte, error) {
	var p buf
	p.byte(index)
	p.byte(count)
	resp, err := c.do(CmdGetSprites, p.b)
	if err != nil {
		return nil, err
	}
	var out [][]byte
	for i := 0; i+5 <= len(resp); i += 5 {
		s := make([]byte, 5)
		copy(s, resp[i:i+5])
		out = append(out, s)
	}
	return out, nil
}

// GetSpritePatterns reads count 256-byte sprite patterns from index via CMD_GET_SPRITE_PATTERNS.
func (c *Client) GetSpritePatterns(index, count byte) ([][]byte, error) {
	var p buf
	p.byte(index)
	p.byte(count)
	resp, err := c.do(CmdGetSpritePatterns, p.b)
	if err != nil {
		return nil, err
	}
	var out [][]byte
	for i := 0; i+256 <= len(resp); i += 256 {
		pat := make([]byte, 256)
		copy(pat, resp[i:i+256])
		out = append(out, pat)
	}
	return out, nil
}

// GetSpritesPalette reads a 256-entry sprite palette via CMD_GET_SPRITES_PALETTE: index(1) in, 256
// little-endian colour words out.
func (c *Client) GetSpritesPalette(index byte) ([]uint16, error) {
	var p buf
	p.byte(index)
	resp, err := c.do(CmdGetSpritesPalette, p.b)
	if err != nil {
		return nil, err
	}
	r := reader{b: resp}
	out := make([]uint16, 0, 256)
	for r.remaining() >= 2 {
		out = append(out, r.word())
	}
	return out, nil
}

// SpritesClip is CMD_GET_SPRITES_CLIP_WINDOW_AND_CONTROL's reply.
type SpritesClip struct {
	XL, XR, YT, YB, Control byte
}

// GetSpritesClip reads the sprite clip window and control byte.
func (c *Client) GetSpritesClip() (SpritesClip, error) {
	resp, err := c.do(CmdGetSpritesClip, nil)
	if err != nil {
		return SpritesClip{}, err
	}
	r := reader{b: resp}
	return SpritesClip{r.byte(), r.byte(), r.byte(), r.byte(), r.byte()}, r.err
}

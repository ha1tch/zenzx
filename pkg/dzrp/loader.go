// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp

// The loader commands: the four DZRP commands DeZog's `load:` key sends to put a .sna/.z80/.nex
// into the machine, besides SET_REGISTER and WRITE_PORT which the session already answers. For a
// 48K .sna DeZog sends WRITE_BANK for each 8K half of banks 5, 2 and 0 (page index 2*bank+half),
// SET_SLOT for the eight 8K slots with [254 255 10 11 4 5 0 1], SET_BORDER, the registers, and
// INTERRUPT_ON_OFF from the file's IFF2 (read from DeZog 3.7.4's loadBinSna). The shapes are the
// CSpect DeZog plugin's, which DeZog's socket class was written against (dezog-server.md 4.3):
//
//	WRITE_BANK        page(1) data(8192)   -> error(1) text(0-terminated); 00 00 on success
//	SET_SLOT          slot(1) bank(1)      -> error(1)
//	SET_BORDER        colour(1)            -> empty
//	INTERRUPT_ON_OFF  on(1)                -> empty
//
// Page numbering is DeZog's 8K one throughout: RAM page p is 16K bank p/2, half p%2; 254 and 255
// are the two halves of the ROM (the plugin maps 254 to 255 on SET_SLOT, as both mean ROM).

// Loader is implemented by a Machine that takes the loader commands. A machine without it answers
// WRITE_BANK and SET_SLOT with the general error and ignores INTERRUPT_ON_OFF; SET_BORDER needs
// only WritePort and always works.
type Loader interface {
	// WriteBank stores 8192 bytes as DeZog's 8K page: RAM page p into bank p/2 half p%2, 254/255
	// into the ROM's two halves. A page the model does not have is an error, reported to the
	// client as the error text.
	WriteBank(page byte, data []byte) error
	// SetSlot pages bank into slot (DeZog's 8K slots 0-7). A fixed-layout machine (16K/48K)
	// accepts only its own layout and returns an error for anything else; a 128K pages its 0xC000
	// slot and its ROM slot; a Next writes its MMU register.
	SetSlot(slot, bank byte) error
	// SetInterrupts sets IFF1 and IFF2 together.
	SetInterrupts(on bool)
}

// romPageLow and romPageHigh are DeZog's page numbers for the two 8K halves of the ROM.
const (
	romPageLow  = 254
	romPageHigh = 255
)

// bankSize8K is the one bank size WRITE_BANK takes; the plugin refuses any other.
const bankSize8K = 8192

func (s *Session) loader() Loader {
	if s.machine == nil {
		return nil
	}
	l, _ := s.machine.(Loader)
	return l
}

// handleWriteBank answers CMD_WRITE_BANK: page(1) then the bank's bytes. The reply is the error
// byte and a 0-terminated text, empty on success -- `00 00`, the plugin's exact reply.
func (s *Session) handleWriteBank(cmd Command) error {
	r := reader{b: cmd.Payload}
	page := r.byte()
	data := r.rest()
	var p buf
	switch l := s.loader(); {
	case len(data) != bankSize8K:
		p.byte(ErrGeneral)
		p.str("Bank size incorrect!")
	case l == nil:
		p.byte(ErrGeneral)
		p.str("no machine to load into")
	default:
		if err := l.WriteBank(page, data); err != nil {
			p.byte(ErrGeneral)
			p.str(err.Error())
		} else {
			p.byte(ErrOK)
			p.str("")
		}
	}
	return WriteResponse(s.conn, cmd.Seq, p.b)
}

// handleSetSlot answers CMD_SET_SLOT: slot(1) bank(1). The reply is the error byte alone.
func (s *Session) handleSetSlot(cmd Command) error {
	r := reader{b: cmd.Payload}
	slot := r.byte()
	bank := r.byte()
	if bank == romPageLow { // the plugin's own equivalence: both numbers mean the ROM
		bank = romPageHigh
	}
	errByte := ErrGeneral
	if l := s.loader(); l != nil && l.SetSlot(slot, bank) == nil {
		errByte = ErrOK
	}
	return WriteResponse(s.conn, cmd.Seq, []byte{errByte})
}

// handleSetBorder answers CMD_SET_BORDER: colour(1), written to port 0xFE's low three bits. The
// reply is empty.
func (s *Session) handleSetBorder(cmd Command) error {
	r := reader{b: cmd.Payload}
	colour := r.byte() & 0x07
	if s.machine != nil {
		s.machine.WritePort(0x00FE, colour)
	}
	return WriteResponse(s.conn, cmd.Seq, nil)
}

// handleInterruptOnOff answers CMD_INTERRUPT_ON_OFF: on(1), setting IFF1 and IFF2. The reply is
// empty.
func (s *Session) handleInterruptOnOff(cmd Command) error {
	r := reader{b: cmd.Payload}
	on := r.byte() != 0
	if l := s.loader(); l != nil {
		l.SetInterrupts(on)
	}
	return WriteResponse(s.conn, cmd.Seq, nil)
}

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp

// Memory and port commands (docs/proposals/dzenrp.md section 4, wire shapes read from DeZog's
// dzrptransportremote.ts at HEAD 2026-11). All addressing is the 64K view in v1; long addresses
// (bank+1) are a follow-on item. Each handler drives the bound machine's engine surface, the same
// calls the HUD makes.

// handleReadMem answers CMD_READ_MEM (command 8), the memory read DeZog's socket remotes actually
// use (read from its source: sendDzrpCmd(8, [0, addrLo, addrHi, sizeLo, sizeHi]), response = the
// bytes). The payload is a reserved byte, a 16-bit little-endian address, and a 16-bit little-endian
// size; the response is exactly that many bytes from the bound machine, and nothing else. DeZog
// splits a full-64K read into two 32K reads itself, so size is at most 0x8000. This is the command
// behind the disassembly view: without it every read returned empty and the view showed nop fill.
func (s *Session) handleReadMem(cmd Command) error {
	r := reader{b: cmd.Payload}
	r.byte() // reserved
	addr := r.word()
	size := r.word()
	var out buf
	if s.machine != nil && size > 0 {
		out.bytes(s.machine.ReadMem(addr, int(size)))
	}
	return WriteResponse(s.conn, cmd.Seq, out.b)
}

// handleReadMemBlocks answers CMD_READ_MEM_BLOCKS. The client payload is a 4-byte response-length
// header (which the server does not need and skips) followed by one or more block entries, each
// addr(2 LE) size(2 LE). The response is the blocks' bytes, concatenated in request order, and
// nothing else. DeZog splits a 0x10000 read into two 0x8000 blocks itself, so a size here is at
// most 0x8000; a size of 0 reads nothing. No bound machine: an empty body.
func (s *Session) handleReadMemBlocks(cmd Command) error {
	r := reader{b: cmd.Payload}
	r.long() // response-length DWORD, set by the client for its own framing; ignored here
	var out buf
	// The block list runs to the end of the payload; each entry is addr(2) + size(2). pos and b
	// are this package's own reader fields, so the handler reads the remaining length directly
	// rather than add a codec method.
	for r.err == nil && len(r.b)-r.pos >= 4 {
		addr := r.word()
		size := r.word()
		if s.machine != nil && size > 0 {
			out.bytes(s.machine.ReadMem(addr, int(size)))
		}
	}
	return WriteResponse(s.conn, cmd.Seq, out.b)
}

// handleWriteMem answers CMD_WRITE_MEM: a reserved byte, a 16-bit address, then the data to write.
// The reply is empty (acknowledged by the sequence byte alone).
func (s *Session) handleWriteMem(cmd Command) error {
	r := reader{b: cmd.Payload}
	r.byte() // reserved
	addr := r.word()
	data := r.rest()
	if s.machine != nil && len(data) > 0 {
		s.machine.WriteMem(addr, data)
	}
	return WriteResponse(s.conn, cmd.Seq, nil)
}

// handleReadPort answers CMD_READ_PORT: a 16-bit port number in, one byte (the port value) out.
// No bound machine: a single zero byte, the least-surprising reply to a read.
func (s *Session) handleReadPort(cmd Command) error {
	r := reader{b: cmd.Payload}
	port := r.word()
	var v byte
	if s.machine != nil {
		v = s.machine.ReadPort(port)
	}
	return WriteResponse(s.conn, cmd.Seq, []byte{v})
}

// handleWritePort answers CMD_WRITE_PORT: a 16-bit port number and a byte value. The reply is
// empty.
func (s *Session) handleWritePort(cmd Command) error {
	r := reader{b: cmd.Payload}
	port := r.word()
	value := r.byte()
	if s.machine != nil {
		s.machine.WritePort(port, value)
	}
	return WriteResponse(s.conn, cmd.Seq, nil)
}

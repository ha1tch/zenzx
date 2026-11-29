// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp

// State commands (docs/proposals/dzenrp.md section 4). READ_STATE/WRITE_STATE carry the machine's
// whole state as an opaque blob; ZenZX uses its own .zxs snapshot bytes, which the machine already
// writes and reads, so a DeZog "save state" is a free save point. The blob is opaque to DeZog: it
// only ever hands back what READ_STATE gave it.

// handleReadState answers CMD_READ_STATE with the machine's .zxs snapshot bytes. The reply is the
// blob alone. No bound machine, or a snapshot error, yields an empty body (DeZog stores whatever
// it receives; an empty state restores to nothing, which is the honest result of "no machine").
func (s *Session) handleReadState(cmd Command) error {
	var blob []byte
	if s.machine != nil {
		if b, err := s.machine.SnapshotBytes(); err == nil {
			blob = b
		}
	}
	return WriteResponse(s.conn, cmd.Seq, blob)
}

// handleWriteState answers CMD_WRITE_STATE: the payload is a state blob previously produced by
// READ_STATE. It is restored into the bound machine. The reply is empty. A restore error is
// swallowed (the machine keeps its current state); a malformed blob from a non-ZenZX source is
// the client's error, not a transport fault.
func (s *Session) handleWriteState(cmd Command) error {
	if s.machine != nil && len(cmd.Payload) > 0 {
		_ = s.machine.RestoreBytes(cmd.Payload)
	}
	return WriteResponse(s.conn, cmd.Seq, nil)
}

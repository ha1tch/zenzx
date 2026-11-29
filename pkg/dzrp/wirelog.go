// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp

import (
	"encoding/binary"
	"fmt"
	"io"
)

// Wire logging. When a session is given a Logger, every command read from the client and every
// response or notification written back is logged with its name, sequence number and payload. The
// point is to make a DZRP exchange inspectable at the byte level without a packet sniffer: when a
// client (DeZog, or the Go client) sees something it did not expect, the log is the ground truth
// for what actually crossed the socket, in request order.
//
// Inbound commands are logged from Serve, which already has the parsed Command. Outbound frames are
// logged by wrapping the session's conn (logConn): WriteResponse and WriteNotification write to
// s.conn, so wrapping it catches every reply without touching a single handler.

// Logger receives one formatted line per logged event. It is deliberately the shape of a
// testing.T.Logf / log.Printf so a caller can pass either. nil disables logging.
type Logger func(format string, args ...any)

// defaultLogger, when set, is attached to every new session by NewSession. The entry points set it
// from the -dzrp-log flag so a whole run logs the wire; a test sets it to t.Logf. nil (the zero
// value) means no logging, which is the default. It is a package global because the listener
// creates sessions deep inside accept(); a per-session SetLogger is still available for finer
// control.
var defaultLogger Logger

// SetSessionLogger sets the logger attached to every session created afterwards. Pass nil to turn
// wire logging off again. Not safe to change concurrently with sessions being created; call it at
// startup (or from a test before dialling).
func SetSessionLogger(fn Logger) { defaultLogger = fn }

// cmdName maps a command ID to its DZRP name for logs. Unknown IDs render as their number.
func cmdName(id CmdID) string {
	switch id {
	case CmdInit:
		return "INIT"
	case CmdClose:
		return "CLOSE"
	case CmdGetRegisters:
		return "GET_REGISTERS"
	case CmdSetRegister:
		return "SET_REGISTER"
	case CmdWriteBank:
		return "WRITE_BANK"
	case CmdContinue:
		return "CONTINUE"
	case CmdPause:
		return "PAUSE"
	case CmdWriteMem:
		return "WRITE_MEM"
	case CmdSetSlot:
		return "SET_SLOT"
	case CmdGetNextReg:
		return "GET_TBBLUE_REG"
	case CmdSetBorder:
		return "SET_BORDER"
	case CmdSetBreakpoints:
		return "SET_BREAKPOINTS"
	case CmdRestoreMem:
		return "RESTORE_MEM"
	case CmdLoopback:
		return "LOOPBACK"
	case CmdGetSpritesPalette:
		return "GET_SPRITES_PALETTE"
	case CmdGetSpritesClip:
		return "GET_SPRITES_CLIP_WINDOW"
	case CmdGetSprites:
		return "GET_SPRITES"
	case CmdGetSpritePatterns:
		return "GET_SPRITE_PATTERNS"
	case CmdReadPort:
		return "READ_PORT"
	case CmdWritePort:
		return "WRITE_PORT"
	case CmdExecAsm:
		return "EXEC_ASM"
	case CmdInterruptOnOff:
		return "INTERRUPT_ON_OFF"
	case CmdGetSupportedCommands:
		return "GET_SUPPORTED_COMMANDS"
	case CmdReadBankMem:
		return "READ_BANK_MEM"
	case CmdWriteBankMem:
		return "WRITE_BANK_MEM"
	case CmdSetNextRegs:
		return "SET_TBBLUE_REGS"
	case CmdReadMem:
		return "READ_MEM"
	case CmdReadMemBlocks:
		return "READ_MEM_BLOCKS"
	case CmdEnableBreakOnInt:
		return "ENABLE_BREAK_ON_INTERRUPT"
	case CmdAddBreakpoint:
		return "ADD_BREAKPOINT"
	case CmdRemoveBreakpoint:
		return "REMOVE_BREAKPOINT"
	case CmdAddWatchpoint:
		return "ADD_WATCHPOINT"
	case CmdRemoveWatchpoint:
		return "REMOVE_WATCHPOINT"
	case CmdReadState:
		return "READ_STATE"
	case CmdWriteState:
		return "WRITE_STATE"
	case CmdGetMachines:
		return "GET_MACHINES"
	case CmdSelectMachine:
		return "SELECT_MACHINE"
	case CmdGetMachineInfo:
		return "GET_MACHINE_INFO"
	case CmdGetSymbols:
		return "GET_SYMBOLS"
	}
	return fmt.Sprintf("CMD_%d", byte(id))
}

// ntfName maps a notification ID to its DZRP name for logs.
func ntfName(id NtfID) string {
	switch id {
	case NtfPause:
		return "NTF_PAUSE"
	case NtfLog:
		return "NTF_LOG"
	case NtfMachinesChanged:
		return "NTF_MACHINES_CHANGED"
	}
	return fmt.Sprintf("NTF_%d", byte(id))
}

// hexdump renders up to a cap of bytes as space-separated hex, with a trailing count when the
// payload is longer than the cap so a log line stays readable but never hides the true length.
func hexdump(b []byte) string {
	const cap = 32
	if len(b) == 0 {
		return "(empty)"
	}
	if len(b) <= cap {
		return fmt.Sprintf("% X", b)
	}
	return fmt.Sprintf("% X ... (%d bytes)", b[:cap], len(b))
}

// logCommand logs one inbound command.
func (s *Session) logCommand(cmd Command) {
	if s.logger == nil {
		return
	}
	s.logger("dzrp <- %-24s seq=%2d len=%-4d %s", cmdName(cmd.ID), cmd.Seq, len(cmd.Payload), hexdump(cmd.Payload))
}

// logConn wraps a session's conn so every frame written back to the client is decoded and logged.
// It logs on the write path only; reads pass straight through (inbound logging is done from the
// parsed Command in Serve, which is more informative than re-parsing raw bytes here).
type logConn struct {
	io.ReadWriter
	logger Logger
}

// Write decodes the outgoing frame enough to name it (response vs notification) and logs it, then
// forwards the exact bytes. writeFrame always does one Write per frame, so each call here is
// exactly one frame: a 4-byte LE length then the body.
func (c logConn) Write(p []byte) (int, error) {
	if c.logger != nil && len(p) >= 5 {
		bodyLen := binary.LittleEndian.Uint32(p[:4])
		body := p[4:]
		if int(bodyLen) == len(body) {
			// A notification has sequence byte 0 followed by a notification ID; a response has a
			// nonzero low-nibble sequence (or a zero-seq response, indistinguishable from a
			// notification by the first byte alone, but DZRP responses always answer a command with
			// that command's seq, which the handlers set nonzero in practice except where a client
			// legitimately used seq 0). Treat first byte 0 with a known NtfID as a notification.
			if body[0] == 0 && len(body) >= 2 && isKnownNtf(NtfID(body[1])) {
				c.logger("dzrp -> %-24s        len=%-4d %s", ntfName(NtfID(body[1])), len(body)-2, hexdump(body[2:]))
			} else {
				c.logger("dzrp -> %-24s seq=%2d len=%-4d %s", "RESP", body[0], len(body)-1, hexdump(body[1:]))
			}
		}
	}
	return c.ReadWriter.Write(p)
}

// isKnownNtf reports whether id is a notification ID this build emits, so the log can tell a
// notification from a zero-seq response.
func isKnownNtf(id NtfID) bool {
	switch id {
	case NtfPause, NtfLog, NtfMachinesChanged:
		return true
	}
	return false
}

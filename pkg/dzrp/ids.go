// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp

// CmdID is a DZRP command ID (the byte after the sequence number in a command frame). The values
// are DeZog's own (design/DeZogProtocol.md, read 2026-11-28); the 52-55 range is the DZENRP
// extension, numbered after DZRP's last command (51).
type CmdID byte

const (
	CmdInit                 CmdID = 1
	CmdClose                CmdID = 2
	CmdGetRegisters         CmdID = 3
	CmdSetRegister          CmdID = 4
	CmdWriteBank            CmdID = 5
	CmdContinue             CmdID = 6
	CmdPause                CmdID = 7
	CmdReadMem              CmdID = 8
	CmdWriteMem             CmdID = 9
	CmdSetSlot              CmdID = 10
	CmdGetNextReg           CmdID = 11
	CmdSetBorder            CmdID = 12
	CmdSetBreakpoints       CmdID = 13
	CmdRestoreMem           CmdID = 14
	CmdLoopback             CmdID = 15
	CmdGetSpritesPalette    CmdID = 16
	CmdGetSpritesClip       CmdID = 17
	CmdGetSprites           CmdID = 18
	CmdGetSpritePatterns    CmdID = 19
	CmdReadPort             CmdID = 20
	CmdWritePort            CmdID = 21
	CmdExecAsm              CmdID = 22
	CmdInterruptOnOff       CmdID = 23
	CmdGetSupportedCommands CmdID = 24
	CmdReadBankMem          CmdID = 25
	CmdWriteBankMem         CmdID = 26
	CmdSetNextRegs          CmdID = 27
	CmdReadMemBlocks        CmdID = 28
	CmdEnableBreakOnInt     CmdID = 39
	CmdAddBreakpoint        CmdID = 40
	CmdRemoveBreakpoint     CmdID = 41
	CmdAddWatchpoint        CmdID = 42
	CmdRemoveWatchpoint     CmdID = 43
	CmdReadState            CmdID = 50
	CmdWriteState           CmdID = 51

	// DZENRP extension (docs/proposals/dzenrp.md section 2).
	CmdGetMachines    CmdID = 52
	CmdSelectMachine  CmdID = 53
	CmdGetMachineInfo CmdID = 54
	CmdGetSymbols     CmdID = 55
)

// NtfID is a DZRP notification ID (the byte after the zero sequence number in a notification
// frame).
type NtfID byte

const (
	NtfPause           NtfID = 1
	NtfLog             NtfID = 2
	NtfMachinesChanged NtfID = 3 // DZENRP extension
)

// MachineType is the DZRP machine-type byte returned in CMD_INIT (the memory model). DeZog
// throws on an unknown type, so a value of 0 is never sent.
type MachineType byte

const (
	MachineUnknown MachineType = 0
	MachineZX16K   MachineType = 1
	MachineZX48K   MachineType = 2
	MachineZX128K  MachineType = 3
	MachineZXNext  MachineType = 4
)

// Protocol version answered in CMD_INIT. ZenZX answers DZRP 2.2.0 until the DZENRP extension is
// in the published spec; DeZog requires the major equal and the minor at least its own.
const (
	VersionMajor byte = 2
	VersionMinor byte = 2
	VersionPatch byte = 0
)

// Break reasons for NTF_PAUSE (docs/proposals/dzenrp.md section 5).
const (
	BreakNone       byte = 0 // a step, or one of CMD_CONTINUE's temporary breakpoints
	BreakManual     byte = 1 // CMD_PAUSE
	BreakBreakpoint byte = 2
	BreakWatchRead  byte = 3
	BreakWatchWrite byte = 4
	BreakOther      byte = 255 // reason string carries the detail (a stop condition)
)

// Error bytes. DZRP uses 0 = ok, 1 = general error in several responses; the DZENRP commands add
// a "no such machine" and an "extension off".
const (
	ErrOK           byte = 0
	ErrGeneral      byte = 1
	ErrNoMachine    byte = 1 // in a DZENRP response, 1 means "no such machine"
	ErrExtensionOff byte = 2
)

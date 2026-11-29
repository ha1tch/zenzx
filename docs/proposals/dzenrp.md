# DZENRP: remote debugging over DZRP, extended with machines and introspection

Updated: 2026-11-28

A plan for [T-112](../TRACKING.md): a transport that lets DeZog (the VS Code debugger Spectrum
developers use) attach to a running ZenZX. It speaks DZRP, DeZog's own binary protocol, so that a
stock DeZog connects with no plugin and no change on its side; and it extends DZRP with
introspection and machine selection -- the **DZENRP** extension -- so that a client that knows
it reaches every machine of a `-multi` run over one socket. It is not a second protocol: four
more DZRP commands and one notification, discovered through the capability bitfield like every
other, proposed upstream as a contribution to DZRP, and invisible to a client that does not ask. Nothing here is built. It binds to the shared core of
[debugcore.md](debugcore.md) (`pkg/debug`: `Engine`, `Operand`, `Condition`, the machine's
`Symbols`) and to no line grammar.

Decisions are made here, not deferred. What is built against this note is reconciled at the top
of it afterwards.

## 1. What DZRP is, as DeZog speaks it today

Read 2026-11-28 from DeZog's `design/DeZogProtocol.md` and its source (`src/remotes/dzrp`,
`src/remotes/dzrptransport`), the latter at the commit current that day.

**Framing.** A command is 4 bytes of little-endian length (counting what follows the command
ID), a sequence number byte (1-15), a command ID byte, then the payload. A response is 4 bytes of
length, the sequence number (low 4 bits), then the payload. A notification is 4 bytes of length,
sequence number 0, a notification ID, then the payload. Strictly request-response: the client
sends no command until the previous response is in; notifications are unsolicited and never
acknowledged.

**Version.** DeZog sends its DZRP version in `CMD_INIT` and checks ours: the major must be equal
and our minor must be at least its own. DeZog's constant is `[2, 2, 0]`. ZenZX answers **2.2.0**.
A machine type byte comes back with it: 1 = ZX16K, 2 = ZX48K, 3 = ZX128K, 4 = ZXNEXT; 0 is
"unknown" in the spec but DeZog throws on it, so ZenZX never sends 0 (section 3). A client
whose major is not 2 gets error byte 1 in the `CMD_INIT` response, with the version bytes still
filled in truthfully: DeZog judges from the bytes, not from our error. The program-name string
in the response is `ZenZX <version> (build <n>)`, as `-version` prints it. A command ZenZX does
not implement at all, if a client sends one anyway, is answered with the sequence byte and no
payload and logged once; the bitfield is the contract, and DeZog never sends what it was told
is absent.

**Capabilities.** DeZog calls `CMD_GET_SUPPORTED_COMMANDS` (24) after `CMD_INIT` and reads a
bitfield (bit N = command N, up to 32 bytes, so IDs to 255): it disables what is not advertised,
and if `CMD_ADD_BREAKPOINT` is absent it falls back to its "simple mode" (`CMD_SET_BREAKPOINTS`).
So a partial implementation that tells the truth degrades cleanly. There is no machine-list or
machine-select command, and the machine type is read once at init.

**Connection.** DeZog is the TCP client. `launch.json` names the target:
`"remoteType": "dzrp", "dzrp": {"hostname": "localhost", "port": N, "timeout": 5}`; the port
defaults to 14000 and the timeout to 5 seconds (commands must answer within it).

**The commands, by ID.** 1 INIT, 2 CLOSE, 3 GET_REGISTERS, 4 SET_REGISTER, 6 CONTINUE, 7 PAUSE,
9 WRITE_MEM, 10 SET_SLOT, 11 GET_NEXTREG, 13 SET_BREAKPOINTS, 14 RESTORE_MEM, 15 LOOPBACK, 16-19
sprites and palette (Next), 20 READ_PORT, 21 WRITE_PORT, 22 EXEC_ASM, 23 INTERRUPT_ON_OFF, 24
GET_SUPPORTED_COMMANDS, 25 READ_BANK_MEM, 26 WRITE_BANK_MEM, 27 SET_NEXTREGS, 28 READ_MEM_BLOCKS,
39 ENABLE_BREAK_ON_INTERRUPT, 40 ADD_BREAKPOINT, 41 REMOVE_BREAKPOINT, 42 ADD_WATCHPOINT, 43
REMOVE_WATCHPOINT, 50 READ_STATE, 51 WRITE_STATE. Notifications: 1 NTF_PAUSE, 2 NTF_LOG. Free
IDs: 5, 8, 12, 29-38, 44-49, 52-255.

**The ones that shape the design.** `CMD_CONTINUE` carries up to two temporary breakpoints and
an "alternate command" (0 none, 1 step-over with a PC range, 2 step-out), answers at once with
the sequence number only, and the stop comes later as `NTF_PAUSE` (reason 0 none, 1 manual, 2
breakpoint, 3 watchpoint read, 4 watchpoint write, 255 other with a text; the address and bank+1
of the hit). `CMD_GET_REGISTERS` returns PC SP AF BC DE HL IX IY AF' BC' DE' HL' R I IM and then
the slots (bank per slot). `CMD_ADD_BREAKPOINT` takes an address, bank+1 (0 = plain 64K
address) and a 0-terminated condition, and returns an ID. `CMD_ADD_WATCHPOINT` takes a range
and an access mask (bit 0 read, bit 1 write). `CMD_READ_MEM_BLOCKS` reads several blocks in one
round trip. `CMD_READ_STATE`/`CMD_WRITE_STATE` carry an opaque blob the remote defines.

## 2. DZENRP: the extension, as a contribution to DZRP

DZENRP is not a second protocol. It is a set of DZRP commands -- framed, numbered, versioned
and advertised exactly as DZRP's own -- that ZenZX implements now and proposes upstream, so that
the DZRP side (DeZog, and any other remote) can take them up without implementing anything
separately. There is no handshake of its own and no version of its own: a client discovers the
extension the way it discovers every DZRP command, by its bit in `CMD_GET_SUPPORTED_COMMANDS`.
A client that does not know the bits ignores them; a client that does uses the commands.

Four commands and one notification, numbered after DZRP's last (50, 51), in DZRP's own style.
Multi-byte values little endian, strings 0-terminated, the sequence byte first in every
response, as DZRP. Every extension response then begins with an **error byte** (0 = ok, 1 = no
such machine, 2 = extension off) before its body, so a client can always tell a refusal from
data; the bodies below follow that byte. Machine ids are one byte, so a run has at most 255
machines, which `-multi` does not reach.

| ID | Name | Request | Response (after the sequence byte) |
|---|---|---|---|
| 52 | `CMD_GET_MACHINES` | none | error (1); count (1); then per machine: id (1, stable for the run, section 3), DZRP machine type (1), model name string (`48K`, `128K`, `+3`, `Next`, `TS2068`...), CPU string (`Z80`, `Z80N`), clock Hz (4), listen port (2, 0 = none), flags (1: bit 0 listening, bit 1 selected by this session, bit 2 stopped), display name string (the dock's, `Machine 2 - 128K`). Sending it also subscribes the session to `NTF_MACHINES_CHANGED` |
| 53 | `CMD_SELECT_MACHINE` | id (1) | error (0 ok, 1 no such machine); DZRP machine type (1) of the selected machine |
| 54 | `CMD_GET_MACHINE_INFO` | none | error (1); the selected machine's `CMD_GET_MACHINES` entry, then: frame rate (1), cycles per frame (4), ROM size (2), symbol count (2), breakpoint count (1), watchpoint count (1), stop-condition count (1), program name string as `CMD_INIT` gives it |
| 55 | `CMD_GET_SYMBOLS` | none | error (1); count (2); then per name: address (2), kind (1: 0 label, 1 constant), name string -- the machine's symbol table, so a client can name addresses without the `.sld` it may not have |
| NTF 3 | `NTF_MACHINES_CHANGED` | -- | the `CMD_GET_MACHINES` response body without its error byte: sent when the dock adds or removes a machine, **only to a session that has sent `CMD_GET_MACHINES`** -- opt-in by use, so a client that never asked for the list never receives a notification it does not know |

**Selection semantics.** A session is bound to one machine at a time: its engine, its symbols,
its breakpoints. On connect the session is bound to the listener's own machine (section 3).
`CMD_SELECT_MACHINE` rebinds the session to another machine and says its machine type; a client
whose memory model depends on the type (DeZog's does) is expected to send `CMD_INIT` again,
which ZenZX accepts at any time on an open connection and answers for the selected machine.
Breakpoints and watchpoints belong to the machine, not the session: selecting away leaves them
armed, as a developer would want when flipping between two machines that talk to each other.

**Versions.** ZenZX answers DZRP 2.2.0 in `CMD_INIT` until the extension is in the published
spec, and then the version the spec gives it; DeZog accepts any minor at or above its own, so
either passes. The IDs 52-55 and NTF 3 are what ZenZX ships and what the upstream proposal
asks for; if the maintainer assigns others on merging, ZenZX follows the spec and says so in the
CHANGELOG, since the bitfield, not the number, is what a client relies on.

**The contribution.** A pull request against DeZog's `design/DeZogProtocol.md`: the four
commands and the notification in the document's own table style, a History entry, and the
opt-in rule for the notification -- plus a reference to ZenZX as a remote that implements them,
so the maintainer can test against a real one. What DeZog does with them in its UI (a machine
picker, say) is DeZog's call; the commands are useful to any client as they are. Opened after
stage 4 is green, from the sandbox-tested wire format, not before.

**Switching the extension off.** `-dzrp-plain` on the command line, and **Preferences >
Debugger > DZENRP extension** (a checkbox, on by default) in the window; the flag wins for the
run when given. Off means plain DZRP as published: 52-55 are not in the bitfield, a request for
one of them is answered with the response's error byte set to 2 and nothing else,
`NTF_MACHINES_CHANGED` is never sent, and under `-multi` the one-port-per-machine path is all
there is -- which is exactly the path a stock DeZog uses, so this is also how that path is
tested without a second client. On by default because a client that does not know the bits
cannot see them. The setting is per run, not per machine, is saved with the preferences, and is
carried by a Project (T-114) as part of the debug configuration.

## 3. Ports and the clipboard, decided

**Each machine listens on its own port, and the debug port is not the link port.** The `-listen`
link (the two-port SPI-like channel to a program on the machine) is a byte stream with its own
framing between a host program and the Spectrum program; sharing it with a debugger would need
the first bytes to say which protocol follows and would couple two things that have nothing in
common. So: `-dzrp` (a bool; Go's `flag` has no optional value on a non-bool) opens a DZENRP
listener, `-dzrp-port N` sets the base port, default **14000**, DeZog's own default for
`remoteType: "dzrp"`, so a stock DeZog with no port in its config reaches the first machine.
Machines carry a stable id from creation order, 1 upwards, never reused in a run (the dock's
position shifts when a machine is removed; the id does not): machine id N listens on
base+N-1, so a removed machine leaves a gap and the clipboard fragment lists the ports that are
real. A machine added to the dock while running takes its id's port and says so in a toast. No
listener is opened unless `-dzrp` is given: a debugger socket is not on by default. Listening is
on `localhost` only; `-dzrp-host ADDR` widens it for a remote VS Code, and the manual says why
that is a choice to make deliberately.

**A stock DeZog and several machines.** It opens one socket per machine and has one launch
configuration per machine (DeZog runs several sessions at once, one per configuration, with a
compound to start them together). To make that the easiest possible path, ZenZX writes the
configuration for it: **Help and Tools > Copy DeZog configuration** puts on the clipboard a
`launch.json` fragment, through raylib's `SetClipboardText`; `-dzrp-config`, on either binary, prints the
same to standard output and exits, for a script or a headless run. The fragment is also what a restored Project (T-114) regenerates from its
saved ports. Nothing of ours runs in VS Code; the user pastes it into the `configurations`
array of `.vscode/launch.json` (and the `compounds` entry beside it). Its exact shape, from
DeZog's `DzrpTransportType`:

```json
{
  "type": "dezog", "request": "launch", "name": "ZenZX machine 1 (48K)",
  "remoteType": "dzrp",
  "dzrp": {"hostname": "localhost", "port": 14000, "timeout": 5}
},
{
  "type": "dezog", "request": "launch", "name": "ZenZX machine 2 (128K)",
  "remoteType": "dzrp",
  "dzrp": {"hostname": "localhost", "port": 14001, "timeout": 5}
}
```

and, when there is more than one machine, a compound:

```json
{"name": "ZenZX: all machines", "configurations": ["ZenZX machine 1 (48K)", "ZenZX machine 2 (128K)"]}
```

The `sld`/`listFiles` entry that names the program's symbols is the user's to add: ZenZX does
not know which build they are debugging.

**Machine type.** 16K → 1; 48K, TK90X, TK95, TS2068 (classic mode) → 2; 128K, +2, +2A, +3 → 3;
Next → 4. Never 0: DeZog throws on it.

## 4. The engine: what the transport needs that it does not have

Everything the transport does is an engine call; what the engine lacks is added to `pkg/debug`
and used by the HUD too, so no second code path grows beside the first.

1. **Run as the machine's own frame loop, not as a blocking call.** `CMD_CONTINUE` returns at
   once and the stop comes later; the GUI's machine runs frame by frame anyway. So the engine gets
   `RunFrame(cycles int) (StopReason, bool)`: run until a breakpoint, watchpoint or condition
   fires or `cycles` T-states have gone by, checking after every instruction as `Run` does,
   returning whether it stopped. While a session is "continuing", the front end's frame step
   calls `RunFrame(cyclesPerFrame)` instead of the machine's own run, so breakpoints are honoured
   per instruction without the process-global `DebugPCHook` (which an ensemble cannot use), and
   when it reports a stop the session sends `NTF_PAUSE`. The HUD's `run` moves onto the same
   call, which also lifts its run budget from an instruction count to "until it stops".
   What this needs, and is stage 3's first task: the machine's own `RunFrame` today does the
   CPU's cycles and the frame's work (the interrupt at the top of the frame, the ULA, the
   screen, audio, contention) together. It is factored into "run the CPU for N cycles" and "end
   of frame", so that `Engine.RunFrame` drives the first through `MachineView` and the front end
   still does the second whichever ran the CPU -- otherwise a machine driven by the engine has no
   interrupts and no picture. `HALT` inside `RunFrame` is a halted CPU waiting for the frame's
   interrupt, as on the machine: it idles to the end of the frame and is not a stop (`Engine.Run`
   reports `StopHalted`; `RunFrame` does not). A breakpoint traps before the instruction at its
   address runs, and the first instruction of a continue always runs, so continuing from a hit
   does not re-trap at once -- the engine's existing rule.
2. **A reset: not needed.** `exec.go`'s remark that a reset is "handled by the surface, not the
   engine" was about the CLI; no DZRP command resets the machine (DeZog restarts a session by
   closing and re-initialising, or with `WRITE_STATE`), so nothing is added for it in v1.
3. **Conditions on a breakpoint.** DZRP breakpoints carry a condition string. The engine has
   conditions on views (T-113's `Condition`), not on breakpoints. v1: a breakpoint with a
   non-empty condition is refused with "no breakpoint available" (ID 0), which DeZog reports;
   conditional breakpoints are filed as their own item when wanted, built on the same
   `Condition` type (an expression over registers is a different evaluator from a view's
   comparison and is not pretended to be the same).

Also used as they are: `Breakpoint`/`AddBreak`/`DelBreak`, `Watchpoint`, `Regs`/`SetReg`,
`ReadMem`/`WriteMem`, `Symbols`, snapshots for `READ_STATE`/`WRITE_STATE` (the blob is a `.zxs`,
which the machine already writes and reads: a free "save point" from VS Code). Around them the
transport keeps what DZRP needs and the engine should not know:

- **Breakpoint IDs** are a per-machine table, IDs 1-65535 from a counter that reuses freed IDs,
  each entry an address, bank+1 and a temp flag, with a reference count per engine address: two
  DZRP breakpoints at one address (DeZog does set them) are two IDs over one `AddBreak`, and the
  engine breakpoint goes only when the count reaches zero. `CMD_CONTINUE`'s two temporary
  breakpoints are entries with the temp flag, dropped when the run stops, never touching a
  permanent one at the same address. (Not "address + 1": `0xFFFF + 1` does not fit the 2-byte
  ID, and one ID per address cannot hold two breakpoints.)
- **Long addresses** (bank+1) are accepted and ignored in v1: a breakpoint traps on its 64K
  address whatever bank is paged, and `NTF_PAUSE` reports bank+1 = 0. The manual says so as a
  limitation of the 64K view; bank-aware breakpoints are a follow-on item together with the Next
  commands.
- **Slots** in `CMD_GET_REGISTERS` must be what DeZog's memory model for the machine type
  expects, or long-address stepping breaks silently. The layouts below are taken verbatim from
  DeZog's `src/remotes/MemoryModel/zxspectrummemorymodels.ts` and `zxnextmemorymodels.ts` (read
  at HEAD, 2026-11); the stage-2 test asserts the exact slot count and bank numbering per type
  against them, so nothing is guessed from the hardware.

  | Type | Slots | Each | Slot ranges → initial bank (DeZog bank numbers) |
  |------|-------|------|--------------------------------------------------|
  | 16K  | 2 | 16K | `0000` ROM · `4000` RAM. (`8000`-`FFFF` unassigned; DeZog gives 2 slots) |
  | 48K  | 2 | 16K | `0000` ROM · `4000`-`FFFF` one RAM block |
  | 128K | 4 | 16K | `0000`→8 (ROM0; ROM1=9) · `4000`→5 · `8000`→2 · `C000`→0 (RAM 0-7) |
  | Next | 8 | 8K  | `0000`→255 · `2000`→255 · `4000`→10 · `6000`→11 · `8000`→4 · `A000`→5 · `C000`→0 · `E000`→1 |

  Bank 255 (`0xFF`) on the Next is the 16K ROM straddling slots 0 and 1 (bankSize 0x4000); RAM
  banks are 0-223 (0-95 unexpanded). The 128K ROM slot pages bank 8 or 9 by port `0x7FFD` bit 4;
  its `C000` slot pages RAM 0-7 by bits 0-2. `CMD_GET_REGISTERS` returns one bank number per slot
  in this numbering; a classic machine with no `CMD_GET_SLOTS` support simply reports these as the
  paged-in set. Nothing here is guessed from the hardware.
- **Watchpoints**: a write-access range becomes one engine watch per byte, capped at 256 bytes
  (larger refused with the watchpoint error byte); read access refused the same way.
- **Registers**: the authoritative numbering is DeZog's `Z80_REG` enum
  (`src/remotes/z80registers.ts`, read at HEAD 2026-11), not invented here.

  `CMD_GET_REGISTERS` returns a little-endian `uint16` array, one word per enum slot 0-13, then
  a word slot-count and one word per slot (the §4 slot table): `[0]`PC `[1]`SP `[2]`AF `[3]`BC
  `[4]`DE `[5]`HL `[6]`IX `[7]`IY `[8]`AF' `[9]`BC' `[10]`DE' `[11]`HL' `[12]`(I<<8)|R `[13]`IM
  `[14]`len(slots) `[15..]`slots. AF packs A in the high byte, F in the low (and so for the pairs);
  IR is read-only here (I and R are set individually).

  `CMD_SET_REGISTER` takes a register *number* (that same enum) and a 16-bit value. The full
  36-entry map, with the facade name each drives:

  | # | reg | facade | # | reg | facade | # | reg | facade |
  |---|-----|--------|---|-----|--------|---|-----|--------|
  | 0 | PC | PC | 12 | IR | (I,R) ro | 24 | IYL | IYL |
  | 1 | SP | SP | 13 | IM | IM | 25 | IYH | IYH |
  | 2 | AF | AF | 14 | F | F | 26 | F' | F' |
  | 3 | BC | BC | 15 | A | A | 27 | A' | A' |
  | 4 | DE | DE | 16 | C | C | 28 | C' | C' |
  | 5 | HL | HL | 17 | B | B | 29 | B' | B' |
  | 6 | IX | IX | 18 | E | E | 30 | E' | E' |
  | 7 | IY | IY | 19 | D | D | 31 | D' | D' |
  | 8 | AF' | AF' | 20 | L | L | 32 | L' | L' |
  | 9 | BC' | BC' | 21 | H | H | 33 | H' | H' |
  | 10 | DE' | DE' | 22 | IXL | IXL | 34 | R | R |
  | 11 | HL' | HL' | 23 | IXH | IXH | 35 | I | I |

  The facade (`zenzx.DebugView`) and `pkg/debug.Regs` carry only the main set + IX/IY halves +
  I/R/SP/PC/WZ/IFF today; the zen80 core has the alternate set (`A_`,`F_`,...`L_`) and `IM`. Stage 2
  extends `Regs` with those eight alternate bytes and `IM`, has the facade copy them from the CPU,
  and adds the `SetReg` names (`AF'`,`BC'`,...,`IM`, and the single halves). The stage-2 test sets
  every one of the 36 and reads it back, since not all of these names exist on the facade yet.

## 5. Threads, state and sessions

The listener and each connection run on their own goroutines and never touch the machine. A
connection decodes a frame into a request, posts it on the machine's command queue, and waits
for the reply; the front end drains the queue at the top of each frame, on the machine's own
thread -- which in the window is the GUI thread -- exactly as the scheduler's actions run. The
HUD does not queue: it already runs on that thread and calls the engine directly, so the two
never race. The queue is drained on every frame the window draws, including frames in which a
dialog or a menu has the machine paused: a client waiting on a reply must not time out (5 s)
because the user opened Preferences. Latency is at most one frame (20 ms); DeZog's timeout is 5 s. `CMD_PAUSE` is the
one command whose effect is "stop continuing", answered on the same tick; `NTF_PAUSE` goes out
from the frame that saw the stop. Under `-multi`, each machine has its own queue; a session bound
to machine N posts to N's.

**One debug state per machine.** Whether a machine is running or stopped, and by whom, lives
today in `hudSession`; headless has no HUD and a session must see the same state the HUD does.
So the state moves onto the machine, beside its `Symbols`: `running`, `stopped` (with who
stopped it: the HUD, a session, a condition, a breakpoint), and `continuing` (a session asked
for `CMD_CONTINUE`; the frame loop drives `RunFrame`). The HUD, the scheduler and every session
read and set this one field, and the engine's breakpoints, watchpoints and views are the single
source of truth, so a breakpoint set from VS Code shows in the HUD's `break` list and a stop
from either is reported in the HUD's transcript the same way ("stopped by VS Code at 8006"). One
driver at a time: the last `run`/`CONTINUE` wins, and a stop notifies the session only if the
session was the one continuing.

**Headless** runs the queue too: with `-dzrp` and no `-frames`, `zenzx-headless` runs until
`CMD_CLOSE` or SIGINT, and keeps ticking at 50 Hz while the machine is stopped so that commands
are still served.

**Session lifetime.** One client per port: a second connection while one is open is refused
(closed at once; DZRP is one-to-one). `CMD_INIT` may be sent again on an open connection and
answers for the selected machine. `CMD_CLOSE`, or a connection that drops, ends the session the
same way: its temporary breakpoints go, a machine the session had stopped is resumed, and the
permanent breakpoints, watchpoints and views stay -- they are the machine's, not the session's.
A machine removed from the dock closes its listener; a client on it sees the socket close.

**Stop reasons on the wire.** A permanent breakpoint → 2 with its address; one of
`CMD_CONTINUE`'s two temporary breakpoints → 0 ("no reason", which is how the spec describes a
step: DeZog steps by continuing to a temporary breakpoint at the next instruction, or two where
a branch can go either way), and stage 3 reads DeZog's `NTF_PAUSE` handling in
`dzrpremote.ts` to confirm which reason it expects for its own steps before this is coded, since
getting it wrong mis-shows every step; write watchpoint → 4; `CMD_PAUSE` → 1, and
`NTF_PAUSE` is sent after every `CMD_PAUSE` response even when the machine was already stopped;
a view's condition (T-113) → 255 with the same text the HUD prints ("FRAMES >= 600, it is
600"); `run to` from the HUD while a session is attached → 0 with no text.

## 6. Scope of v1, command by command

| Command | v1 | Note |
|---|---|---|
| INIT, CLOSE, GET_SUPPORTED_COMMANDS, LOOPBACK | yes | version 2.2.0; the bitfield tells the truth |
| GET_REGISTERS, SET_REGISTER | yes | slots exactly as DeZog's memory model for the type expects (section 4, read from its source, not guessed) |
| READ_MEM_BLOCKS, WRITE_MEM | yes | the 64K space as the machine maps it now |
| CONTINUE, PAUSE, NTF_PAUSE | yes | alternate command 0 only (DeZog does step-over itself); 1 and 2 refused |
| ADD/REMOVE_BREAKPOINT | yes | 64K addresses; bank+1 accepted and ignored (section 4); condition refused (section 4.3) |
| ADD/REMOVE_WATCHPOINT | yes | write access; read access refused |
| READ_STATE, WRITE_STATE | yes | a `.zxs` blob |
| SET_BREAKPOINTS, RESTORE_MEM | no | the "simple mode" pair; not needed while ADD_BREAKPOINT is advertised |
| READ_PORT, WRITE_PORT | yes | through the machine's port bus |
| SET_SLOT, GET_NEXTREG, SET_NEXTREGS, READ/WRITE_BANK_MEM, sprites, palette | no | Next-specific; a Next advertises them absent and DeZog works in the 64K view; filed as a follow-on item when a Next developer asks |
| EXEC_ASM, INTERRUPT_ON_OFF, ENABLE_BREAK_ON_INTERRUPT | no | advertised absent |
| 52-55 and NTF 3 (the extension) | yes | all of section 2 |

## 7. Build order

Six stages, each green before the next: `go build ./... && go vet ./... && go test ./pkg/...`,
the headless suite, and the GUI suite under Xvfb at stages 3, 4 and 6; one `repoman ed mark` per
stage. The package is `pkg/dzrp` (the codec and the DZRP/DZENRP session, pure Go, no front end)
with the listener wired in `zenzx_gui.go` and `zenzx_headless.go` as the scheduler is.

| Stage | Add | Green when |
|---|---|---|
| 1. Codec and handshake | `pkg/dzrp`: frame reader/writer, command and notification IDs, `INIT`/`CLOSE`/`GET_SUPPORTED_COMMANDS`/`LOOPBACK` over a `MachineView`-less stub; a Go test client that speaks the wire format, in `pkg/dzrp/dzrptest` so the root package's tests can import it too | round trips under test: a DeZog-shaped `CMD_INIT` gets 2.2.0 and the right machine type; a 3.x client is refused; the bitfield names exactly the v1 set |
| 2. Inspection | `GET_REGISTERS`, `SET_REGISTER`, `READ_MEM_BLOCKS`, `WRITE_MEM`, `READ_PORT`, `WRITE_PORT`, `READ_STATE`/`WRITE_STATE` over the engine | each verified against the engine's own reads on the 48K ROM, under test |
| 3. Execution | the machine's `RunFrame` factored into CPU cycles and end-of-frame (section 4.1); engine `RunFrame` and `Reset`; the per-machine debug state moved out of `hudSession` (section 5); `CONTINUE`/`PAUSE`/`NTF_PAUSE`; the breakpoint ID table; breakpoints and watchpoints; the command queue on the frame loop; the HUD's `run` moved onto `RunFrame`; headless running until close | a test client sets a breakpoint, continues, and receives `NTF_PAUSE` at it in headless; the HUD's own tests unchanged; GUI suite green |
| 4. Machines | `-dzrp`, per-machine listeners under `-multi`, commands 52-55 and `NTF_MACHINES_CHANGED`, `-dzrp-plain` and the Preferences checkbox, the clipboard item and `-dzrp-config` | two machines on two ports under test; one session selects the second and reads its registers; the pasted fragment parses as JSON and names both |
| 5. With DeZog itself | the manual's "Connect from VS Code" page written from a real session: a 48K program with an `.sld` from sjasmplus, breakpoint, step, watch; the same on a 128K | recorded in the manual with the DeZog version used; the launch.json is the one `-dzrp-config` printed |
| 6. Close | reconciliation banner; the upstream pull request opened; T-112 closed; follow-on items filed (conditional breakpoints, Next commands) | register and provenance checks |

Stage 5 is the only one that needs a VS Code, which the sandbox does not have: it is run on the
user's machine from a checkpoint of stage 4, and what ran, where and when is recorded in the
manual and the register.

## 8. Debug state in snapshots, and what the debugger shows of its symbols

Two requirements raised 2026-11-28 that belong to T-114 (the saved debug session) and are
recorded here because the register was not writable at the time; T-114 is to point at this
section.

**A snapshot carries the debug state, and so does a multi-snapshot.** Not only the Project
(the `-multi` snapshot) but a single machine's snapshot carries its debugging state: the symbol
table and the files it was read from, in order; the views with their symbol source, groups and
types; the stop conditions; the breakpoints and watchpoints; the DZENRP extension setting; and
the **listen port and whether a listener was open**. Restoring the snapshot restores all of it
and re-opens the listener on that port, so a developer who saved mid-session reopens the file
and a DeZog client reconnects to the same port with nothing re-typed. The carrier is ZenZX's own
`.zxs`, which is ours to extend: the debug state is an optional block in it, absent from a
snapshot taken with no debugging state, ignored by a reader that does not know it, and never
written into `.sna`, `.z80` or `.szx`, which have no room for it and belong to other programs.
A Project embeds one such block per machine beside each machine's state, which is T-114's
multi-snapshot note made concrete: the single-machine block is the unit, and the Project holds
many. A port that is no longer free at restore is reported, not silently moved, as a moved
symbol is. T-114's own session file (`session-save FILE`) is then the same block written on its
own, for the case where the developer wants the debugging state without the machine state.

**The debugger shows what symbols it has.** The HUD of the active machine says which symbol
files are loaded, not only how many names: `sym` alone lists each file read, in order, with its
path and the count it gave, and the most recent one is named in the Watches window's title
line (`Watches -- game.sym`) so it is visible without a command. For that, `debug.Symbols`
records its sources: path, count and the order read, bumped with the table's version, cleared
by `sym -`. This is the same list the snapshot block saves, and the same one `CMD_GET_MACHINE_INFO`
could carry later; it is built once.

## 9. Done when

- A stock DeZog, with the pasted configuration and nothing else, attaches to a 48K and a 128K,
  reads registers and memory, sets a breakpoint, continues, stops at it, steps, and closes; the
  manual says how, with the DeZog version used.
- Under `-multi`, each machine has its port, and the clipboard fragment names them all.
- The test client, without DeZog, covers every v1 command, both refusals (version, condition), two breakpoints at one address removed one at a time, a temporary breakpoint over a permanent one, a second client on a busy port refused, a dropped connection resuming a stopped machine,
  `NTF_PAUSE` for a breakpoint and a watchpoint, and the DZENRP list/select/info/symbols path
  including a session that selects another machine and re-inits.
- `RunFrame` is what the HUD's `run` uses too, and nothing checks breakpoints through
  `DebugPCHook`.
- Nothing of ours runs in VS Code, and `NTF_MACHINES_CHANGED` reaches no client that did not
  send `CMD_GET_MACHINES`.
- The upstream pull request against `design/DeZogProtocol.md` is opened, from the tested wire
  format.
- With `-dzrp-plain` (or the checkbox off) the bitfield has no bit above 51, `CMD_GET_MACHINES`
  gets error 2, and the whole stock-DeZog done-when above passes unchanged -- under test, both
  modes, from the same test client.
- Section 8, which is T-114's to build: a `.zxs` saved with a listener open restores with the
  listener open on the same port, under test in headless; `sym` alone names the files read.

# DeZog and ZenZX: the VS Code debugging workflow, and what completes it

Updated: 2026-11-29

Companion to [dzenrp.md](dzenrp.md), which designed the transport (T-112) and whose stages 1 to 4
are built. This note is written after stage 5 was run for real -- DeZog 3.7.4 in VS Code against
the transport, every exchange logged with `-dzrp-log` -- and after reading the two servers DeZog
was written against: the CSpect DeZog plugin (`Commands.cs`, DZRP 2.2.0) and the ZX Next serial
server dezogif (`commands.asm`, `message.asm`). It states the developer workflow, the division of
labour between the tools, the contract ZenZX has to meet, and the gaps between that contract and
the transport as built. Where it contradicts dzenrp.md, this note is current (section 7).

Everything marked *verified* was read on the wire, in DeZog's source, or in the two servers'
source during the session.

**Status (build 4, 2026-11-29):** 4.0 to 4.5 are implemented and tested, and the live session
of section 3 now ends with DeZog stopped at `level3`, nested.asm:54, the registers and a six-deep
Call Stack shown, "Breakpoint hit @802Bh (bank=1)" in its console -- the happy path of section 1
end to end over `loadObjs`. What remains is section 4.6 (the recordings) and stage 6.

## 1. The workflow

Three commands and a launch configuration:

```sh
zenas assemble prog.asm prog.bin --sld        # writes prog.bin and prog.sld
zenzx -dzrp on                                 # listens; -dzrp-config prints the launch.json
code .                                         # paste the config, set breakpoints, F5
```

For a binary with no source, `zendis --org 0x8000 --sld=prog.sld prog.bin` writes the same SLD
and a disassembly listing (`prog.asm`) that DeZog opens as the source.

Who does what, and what it is already proven to do:

| part | role | state |
|---|---|---|
| zenas / zendis | write the sjasmplus SLD v1 (labels with source lines, one trace record per instruction, `+used` trait); zendis also writes the listing it points at | done; SLD identical field for field to sjasmplus 1.24.1 on the same program, and to DeZog's own sample project (*verified*) |
| DeZog | reads the SLD on the client; loads the program into the machine over DZRP (`load`, or `loadObjs` + `execAddress`); sets breakpoints by address; evaluates breakpoint conditions, ASSERTIONs and LOGPOINTs itself; unwinds the call stack from `topOfStack` | stock DeZog; nothing of ours runs in VS Code |
| ZenZX | the DZRP server: registers, memory, ports, breakpoints, continue/pause, stop notifications, the four loader commands | attaches, loads, stops at a source breakpoint (*verified*); gaps in section 4 |

Nothing crosses the wire but runtime state. Symbols never do, for any DeZog remote: the ZX Next
serial server, the built-in simulator, ZEsarUX and CSpect all get them from a file on the client.
So "symbol parity with CSpect" was never an emulator or protocol concern, and it is finished on the
assembler side. (*verified*)

## 2. The facts that fix the design

- **DeZog does not negotiate and does not check who it is talking to.** INIT's reply is read for
  three things (*verified* in `sendDzrpCmdInit`): the DZRP version (same major, minor not below
  DeZog's own, or the launch fails), the machine type (selects the memory model: 48K, 128K, Next),
  and a program name (displayed, never compared). There is no capability exchange --
  `CMD_GET_SUPPORTED_COMMANDS` (24) is not in DeZog 3.7.4's enum and never appeared on the wire --
  and no fingerprint.
- **`remoteType` in launch.json decides everything else.** Each remote type is a class with its
  feature switches as constants. The one that speaks DZRP over a socket is `cspect`, so a stock
  DeZog reaches ZenZX through it. That class sends a fixed command set and turns off, by constant,
  WPMEM watchpoints, state save/restore and break on interrupt (the plugin compiled watchpoints
  out because of a CSpect emulator bug; DeZog's gate records that, not a protocol limit). Whatever
  ZenZX implements beyond the set is never asked for; whatever is in the set must be answered
  exactly, because a missing or malformed reply aborts the launch rather than degrading.
- **The loader is shared code.** `load` of `.sna`/`.z80`/`.nex`, `loadObjs`, `execAddress` and
  `topOfStack` are handled by the DZRP base class and sent as plain commands; the simulator applies
  the same semantics to its own memory. `smartload` and `load-binary` are ZEsarUX's text commands
  and have nothing to do with this path. (*verified*)
- **One VS Code window is one DeZog session.** Under `-multi`, a developer debugs two machines
  with two windows on two ports (`-dzrp-config` prints both). DZENRP's machine selection
  (commands 52-55) is for a client that does not exist yet; it plays no part in this workflow.

So the strategy on the transport is not a mix of servers: it is one contract, the complete
command set of DeZog's socket class with the loader semantics it shares with the simulator, and
ZenZX meets it by answering those commands the way the plugin and dezogif answer them. Above the
transport the workflow is composed freely in launch.json: any symbol parser with any remote, and
the loader keys with any DZRP remote.

## 3. What works today

- INIT, GET/SET_REGISTERS, READ_MEM (command 8), WRITE_MEM, CONTINUE/PAUSE/NTF_PAUSE,
  ADD/REMOVE_BREAKPOINT round-trip with the real client. (*verified*)
- `loadObjs: [{path, start}]` + `execAddress`: ZenZX started with nothing loaded received the
  118-byte test program at 0x8000 as one WRITE_MEM and its PC as a SET_REGISTER. No `-bin` on the
  ZenZX side. (*verified*)
- A breakpoint on a source line became ADD_BREAKPOINT at that line's address (`2B 80 02 00`:
  0x802B, bank byte 2, empty condition) and ZenZX stopped there with NTF_PAUSE reason 2 -- three
  times, once per loop iteration, five frames deep. (*verified*)
- DeZog resumed past each of those stops without showing them (4.1); with 4.1 fixed it stopped,
  read the stack through READ_MEM and then hung on its sixteenth command (4.0). With both fixed
  the stop is shown, the Call Stack unwinds `level3 < level2 < level1 < compute < __MAIN__`
  (with two frames mislabelled where the test program switches stacks, which is the program's
  doing, not the unwinder's), and Continue/stop cycles repeat. (*verified*, 2026-11-29)
- Two machines on two ports, concurrently; a watch added by the client appears in the HUD under
  the "Remote Debugger" group; `-dzrp-break` holds a headless machine at its entry; `-dzrp-log`
  decodes every frame. (*verified*, probe tests)

## 4. The contract and the gaps

The reference behaviour, read from the plugin with dezogif as the second witness:

| behaviour | the plugin (DeZog's reference) | ZenZX today |
|---|---|---|
| INIT | error 0, version 2.2.0, machine type, name; **clears all breakpoints and watchpoints** | version right; machine type from the machine (better than the plugin's fixed ZXNEXT); clears nothing -- 4.2 |
| GET_REGISTERS | 12 words PC SP AF BC DE HL IX IY AF' BC' DE' HL'; **bytes** R, I, IM, 0; a slot-count **byte**; one **byte** per slot (dezogif identical) | words for the count and the slots; 48K slots `{0, 0}` where DeZog's model has `{0, 1}` -- 4.1 |
| NTF_PAUSE | reason, address, **the bank of the slot PC is in, plus one**, text; bank 0 only for a manual pause (dezogif identical) | bank always 0 -- 4.1 |
| reasons | 0 temporary breakpoint (step done), 1 manual, 2 breakpoint, 3/4 watchpoint read/write, 255 other + text | same |
| CONTINUE | two optional temporary 64K breakpoints, cleared at the next stop; alternate-command byte ignored | same |
| ADD_BREAKPOINT | 3-byte long address; **the condition string is not read**; IDs count from 1, never reused | refuses a non-empty condition with ID 0 -- 4.2 |
| WRITE_BANK | 8K page index + 8192 bytes to physical page*0x2000; reply `00 00`; wrong size: error 1 + text | absent -- 4.3 |
| SET_SLOT | slot, bank; 0xFE mapped to 0xFF; reply `00` | absent -- 4.3 |
| SET_BORDER | `OUT (0xFE), colour`; empty reply | absent -- 4.3 |
| INTERRUPT_ON_OFF | IFF1 = IFF2 = flag; empty reply | absent -- 4.3 |
| READ_MEM / WRITE_MEM / READ_MEM_BLOCKS / ports / EXEC_ASM | 64K view of the CPU | handled |
| memory access while running | stop the CPU, access, restart | the engine's own synchronisation |

(WRITE_BANK, READ_MEM and SET_BORDER are marked deprecated in both servers, and DeZog 3.7.4's
socket class still sends all three.)

### 4.0 The sequence number is a whole byte (found by the live session; done)

DeZog numbers commands 1 to 255 and wraps to 1 (`getNextSeqNo`); the plugin echoes the byte as
received. dzenrp.md section 1 said "1-15, low 4 bits", and `WriteResponse` masked the echo to 4
bits, so every sixteenth command's response went out with seq 0 -- a notification to DeZog, which
then waited for its response for ever. No earlier session had got past fifteen commands, so the
first one that stopped properly was the first to hang. Fixed in `codec.go` and both Go clients;
`TestSequenceNumbersRunToTwoFiveFive` sends 300 commands.

### 4.1 Long addresses (done)

DeZog identifies a stop by long address, `address + (bankByte << 16)`, and looks it up in its
breakpoint table by that key, falling back to the 64K address only when no long entry matches.
The breakpoint it set at 0x802B carries bank byte 2 (ZX48K model: bank 0 for 0x0000-0x3FFF, bank 1
above, plus one). Three things in ZenZX disagree with that:

- NTF_PAUSE sends bank 0 at every stop. (*verified*: `02 2B 80 00 00` three times, three
  re-continues.) Fix in `pkg/dzrp/continue.go`, the way both servers do it: at every stop, the
  bank of the slot PC is in, taken from the same slot list GET_REGISTERS reports, plus one; a
  manual pause sends address 0, bank 0.
- `registerBlob` (`registers.go`) writes the slot count and the slots as words; DeZog reads byte 28
  as the count and bytes 29 onward as the slots. On a 48K the bytes `02 00 00 00 00 00` happen to
  decode as two slots `[0, 0]`; a 128K's `{8, 5, 2, 0}` would decode as `[0, 8]`. Fix: a count
  byte and slot bytes (R, I, IM and the reserved byte already land in bytes 24-27).
- `defaultSlots[MachineZX48K]` is `{0, 0}`; the model's bank indexes are `{0, 1}` (16K likewise).

Done when: `registers_test.go` asserts the plugin's byte layout (29 + 2 bytes on a 48K with
slots `[0, 1]`, 29 + 8 on a Next); a `pkg/dzrp` test adds a breakpoint at 0x802B on a 48K and
receives NTF_PAUSE with bank byte 2; the headless e2e asserts three stops with that byte; the
recorded DeZog session shows the stop at `level3` in the editor.

### 4.2 Breakpoints: conditions accepted, INIT clears (done)

DeZog evaluates conditions itself on every hit (`checkConditionAndLog`) and continues when false;
ASSERTIONs and user conditions are the same mechanism, and the plugin does not even read the
string. ZenZX refuses a non-empty condition with ID 0, which DeZog treats as a failed breakpoint.
Fix: accept, store the string, set the breakpoint at the address. Local evaluation through
`pkg/debug`'s conditions is a later option, not needed for correctness.

INIT must clear the session's breakpoints and watchpoints, as the plugin does: DeZog re-sends
every breakpoint on launch, so restarting the debug session against a ZenZX that kept running
otherwise accumulates the previous session's breakpoints under new IDs and stops at lines the
client no longer shows.

Done when: a conditional ADD_BREAKPOINT gets a non-zero ID and stops at its address; a DeZog
ASSERTION in the test source stops and is reported; a test adds a breakpoint, sends INIT, and sees
an empty table.

### 4.3 The loader commands (done)

Implemented as `dzrp.Loader`, an interface the machine adapter satisfies (`dzrp_adapter.go`), with
the handlers in `pkg/dzrp/loader.go`. Proven by replaying the exact sequence below from a real
48K `.sna` through the Go client and comparing every RAM byte, every register, IFF and the border
with ZenZX's own `LoadSNA` of the same file (`TestAdapterLoadSnaMatchesNativeLoad`). That test
also found that the register facade had no `AF` pair, so SET_REGISTER 2 -- AF in every snapshot
DeZog loads, and any AF edit in the Registers view -- was silently dropped; fixed in
`debugview.go`.

With WRITE_BANK (5), SET_SLOT (10), SET_BORDER (12) and INTERRUPT_ON_OFF (23), `load: "prog.sna"`
works as it does on the simulator and on a Next. For a 48K `.sna` DeZog sends (*verified* in
`loadBinSna`): WRITE_BANK for each 8K half of banks 5, 2, 0 (page index `2 * bank16 + half`:
10, 11, 4, 5, 0, 1); SET_SLOT for the eight slots `[254, 255, 10, 11, 4, 5, 0, 1]`; SET_BORDER;
SET_REGISTER for the twelve pairs, R (34), I (35) and IM (13), plus WRITE_PORT 0x7FFD for a 128K
file; INTERRUPT_ON_OFF from IFF2. `.z80` is the same sequence; `.nex` writes each bank as two
halves and sets `[255, 255, 10, 11, 4, 5, 2e, 2e+1]` for entry bank `e`.

Where each lands in ZenZX: WRITE_BANK pages 0 and 1 are the ROM window, written as the ROM image
(`SpectrumMemory.SetROMBank`, what `-rom0` loads -- the CPU's write path drops writes below
0x4000, so a WRITE_MEM there would be lost); RAM pages go to `ram[bank]` (48K: 5, 2, 0 at
0x4000, 0x8000, 0xC000; 128K by bank; Next by 8K page). SET_SLOT on a 48K accepts the fixed
layout and errors on anything else; on a 128K the 0xC000 slot pages through the port 0x7FFD path
and the ROM slot selects ROM0/ROM1. SET_BORDER is the low three bits of port 254. INTERRUPT_ON_OFF
sets IFF1 and IFF2. The Go client (`pkg/dzrpclient`) gains `WriteBank`, `SetBorder` and
`InterruptOnOff`; ZenZX's own `CMD_GET_SUPPORTED_COMMANDS` bitfield gains the four bits (for
DZENRP clients; DeZog never asks).

Done when: a `pkg/dzrp` test replays the `.sna` sequence against a 48K and reads back banks,
registers, border and IFF; the headless e2e loads a real `.sna` from the Go client; a recorded
DeZog session uses `load`.

### 4.4 `-dzrp-config` and the manual page (config, file and Open in VS Code done; manual page open)

Also done: Developer > Open in VS Code... writes the file and opens the project in a new VS Code
window (its own session, so it outlives ZenZX), with the `vscodeCommand` setting (`-vscode` for a
run) naming the instance -- the sandbox's own `code --user-data-dir ... --extensions-dir ...`
was opened this way on the test workspace with the written configuration in it. A Preferences
row for the setting is a new row kind (text) for the Preferences window, filed with the manual
page.

Done 2026-11-29, further than printing: `-dzrp-config-dir DIR` (and Help and Tools >
Developer > Write DeZog config...) merges the configurations into `DIR/.vscode/launch.json`,
replacing only ZenZX's own entries from an earlier run (by name) and keeping every other entry
byte for byte, comments included (a scanner over the JSON-with-comments text, not a round trip);
the project's values are filled from the folder when it holds one `.sld`: the SLD, the `.bin` of
the same name, the lowest label as the entry and the highest label named `*stack*` as the top of
stack. Proven: written into the test workspace and launched unchanged, stop at `level3`. There
is no compound any more: DeZog takes one session per VS Code window and refuses a second
("DeZog is already active"), so two machines are two windows, each with its configuration
picked from the Run dropdown -- the one step a stock DeZog leaves, and what DZENRP's machine
selection removes once a client speaks it.

`-dzrp-config` prints a configuration that connects and nothing more. The one that worked:

```json
{
  "type": "dezog", "request": "launch",
  "name": "ZenZX machine 1 (48k)",
  "remoteType": "cspect",
  "cspect": { "hostname": "127.0.0.1", "port": 14000 },
  "sjasmplus": [{ "path": "prog.sld" }],
  "loadObjs": [{ "path": "prog.bin", "start": "main" }],
  "execAddress": "main",
  "topOfStack": "stack_top",
  "startAutomatically": false,
  "rootFolder": "${workspaceFolder}",
  "tmpDir": ".tmp"
}
```

`main` and `stack_top` resolve through the SLD; `loadObjs` paths are relative to `rootFolder`, and
DeZog refuses to launch if the file is missing (checked before connecting, like list files). So
`-dzrp-config` and the clipboard item emit the `sjasmplus`, `loadObjs`, `execAddress`,
`topOfStack` and `startAutomatically` keys with placeholders and a comment each (after 4.3, a
`load` variant too); the manual's "Connect from VS Code" page shows the three commands of section
1 and the build task from DeZog's sample project rewritten for zenas. Done when the printed config
launches unchanged against a 48K with a `.sld` from zenas.

### 4.5 The hold on the GUI frame loop (done)

`-dzrp-break` holds a served machine at its entry so a debugger reads a still PC, matching
`startAutomatically: false`. The GUI now takes the flag too: its frame loop leaves a held front
machine where it is, and the deck's `runBehind` leaves held machines behind the front one
(`held` hook; `TestDeckRunBehindSkipsHeldMachine`).

### 4.6 To record in the interactive session

- The Call Stack: seen working (section 3). Stepping: watched 2026-11-29 and it found one more
  defect -- a stop at a temporary breakpoint was reported as reason 2, so DeZog continued past
  its own step; reported as reason 0 now (`onlyTemporaryAt`), and step over, into and out land
  where they should (55, 56, the caller's 49). A Restart cycle is still to be watched.
- GET_REGISTERS reports the live paging now (`dzrp_slots.go`: a 128K's four slots with ROM as
  8+n and the +3's special modes, a Next's eight with 254/255 for ROM), so the Memory Banks pane
  and long-address breakpoints follow a program's paging; tested by model, to be watched live
  with a 128K program that pages.
- CONTINUE runs the machine's own frames now (`FrameRunner`, the engine gate): interrupts reach
  the program under DeZog, verified by test (`TestAdapterContinueDeliversInterrupts`, EI; HALT;
  breakpoint after). A live run of a `HALT`-waiting program under DeZog is still to be watched.
- DeZog's Z80 unit-test runner: needs only `topOfStack`, `execAddress`, breakpoints and
  SET_REGISTER, all present; whether it runs clean is unrecorded.
- A 128K session with a 128K `.sna` and port 0x7FFD paging. A +2A/+3 reports as 128K (DeZog has
  no +3 model), so port 0x1FFD paging is invisible to it: a limit to write down.

## 4b. After the happy path: two machines, where they diverge

The practical next workflow -- the same program on two machines (two models, two ROMs, two
builds) and the first instruction where their behaviour parts -- is designed in
[lockstep.md](lockstep.md): the two are stepped one instruction each in turn, compared on a
chosen set (PC, registers, memory ranges, port writes, cycles), and both stopped at the first
difference, which each machine's DeZog shows as a stop with the difference as its text. It needs
nothing from DeZog.

## 5. Not part of this workflow

Dropped from the transport design, because a stock DeZog cannot use them and the workflow does
not need them:

- Capability negotiation. DeZog never asks; `CMD_GET_SUPPORTED_COMMANDS` stays only as DZENRP's
  own query.
- Refusing conditional breakpoints (dzenrp.md 4.3). Superseded by 4.2.
- "bank+1 accepted and ignored" (dzenrp.md section 4). Superseded by 4.1.
- Machine selection over one socket for DeZog (commands 52-55). Stock DeZog uses one port per
  machine; the commands remain in the transport as DZENRP's, for a client that may exist later.

Deferred, as features of other remotes that the socket class does not send for -- reachable only
through the upstream remote type of section 6, and not blocking anything above:

- WPMEM watchpoints (ADD_WATCHPOINT works from the Go client; the HUD shows them).
- State save/restore (READ/WRITE_STATE work from the Go client).
- Break on interrupt (no command exists in DeZog 3.7.4; an engine stop at interrupt entry is cheap
  when one does).
- History, reverse debugging and coverage: the simulator's own, not DZRP; ZenZX's time machine, if
  it is ever exposed, is a DZENRP extension.

## 6. Order, then upstream

1. ~~4.1 -- the three long-address fixes~~ done, and 4.0 with it.
2. ~~4.2 -- conditions and INIT~~ done.
3. ~~4.3 -- the loader commands, their tests, the client's methods~~ done.
4. ~~4.4 and 4.5 -- the config, the GUI hold~~ done; the manual page is open.
5. Stage 5 recorded on a 48K and a 128K, with the DeZog version named (stepping and Restart
   watched; `load` of a `.sna` through DeZog itself).
6. Stage 6: the reconciliation banner on dzenrp.md (section 7 below), T-112 closed, the deferred
   items filed.

Upstream, after stage 5, two pull requests to DeZog: the DZENRP commands and notification in
`design/DeZogProtocol.md` (already planned); and a `dzrp` remote type -- the socket class with
its feature constants read from the server (a new command, or flags in the INIT reply) instead of
fixed. It is a small class, the cspect one being a socket plus a constructor of flags, and it
lifts every deferred item in section 5 for any DZRP server. Until then ZenZX connects as `cspect`,
which is correct DZRP and loses only those items.

## 7. Where dzenrp.md is superseded

For the stage-6 banner:

- Section 1: the sequence number is a byte, 1 to 255, not "1-15, low 4 bits" (4.0).
- Section 2: "DeZog calls `CMD_GET_SUPPORTED_COMMANDS` after INIT" -- it does not.
- Section 4: the GET_REGISTERS layout (word count, word slots) is DeZog's parsed register cache,
  not the wire, which is bytes; the 48K slots are `{0, 1}`, not `{0, 0}`; "bank+1 accepted and
  ignored" -- it is echoed.
- Section 4.3: conditions refused -- they are accepted and evaluated by DeZog.
- Section 6: the "no" rows for SET_SLOT, INTERRUPT_ON_OFF and the loader commands -- all four are
  in the contract.
- Elsewhere in the record: `smartload` is ZEsarUX's, not CSpect's; and the source breakpoint in
  the first interactive run did bind and did stop the machine -- what failed was the stop's bank
  byte (4.1), read at the time from a stack trace taken while DeZog was resuming.

# Debugging with ZenZX

Updated: 2026-11-29

How to debug a program running on a ZenZX machine: in the window, from the command line, from a
script, and from VS Code with DeZog. One debugger lies under all of these -- each machine has its
own debug engine, and the window's debugger, the `zendbg` command, a `.zen` script and a DeZog
session all act on that same engine -- so a breakpoint set in one shows in the others, and the
Watches window shows what any of them asked to see.

Contents

1. [The parts](#1-the-parts)
2. [Getting a program into the machine](#2-getting-a-program-into-the-machine)
3. [Symbols](#3-symbols)
4. [The debugger in the window](#4-the-debugger-in-the-window)
5. [The Watches window](#5-the-watches-window)
6. [Breakpoints, watchpoints and stops](#6-breakpoints-watchpoints-and-stops)
7. [zendbg, the command-line debugger](#7-zendbg-the-command-line-debugger)
8. [Debugging from VS Code with DeZog](#8-debugging-from-vs-code-with-dezog)
9. [Several machines](#9-several-machines)
10. [Scripts and the headless program](#10-scripts-and-the-headless-program)
11. [Looking at the machine](#11-looking-at-the-machine)
12. [Keeping a session](#12-keeping-a-session)
13. [Your own tools](#13-your-own-tools)
14. [Flags and settings](#14-flags-and-settings)

## 1. The parts

| part | what it is | where |
|---|---|---|
| the debugger | a panel in the window, opened with `Alt+D`, with a command line and a transcript | section 4 |
| the Watches window | a small window over the picture showing the variables asked for, read every frame | section 5 |
| `zendbg` | the same commands on a machine with no window, read from the terminal or a pipe | section 7 |
| DeZog | the Z80 debugger extension of VS Code, attached to a running machine over a socket: breakpoints on source lines, registers, memory, disassembly, the call stack | section 8 |
| `.zen` scripts and `zenzx-headless` | running a machine unattended, with screenshots and memory checks | section 10 |

The tools around it: [zenas](https://github.com/ha1tch/zenas) assembles a program and writes
the symbol files every part reads; [zendis](https://github.com/ha1tch/zendis) disassembles a
binary that has no source and writes the same files, so a recovered program is debugged like one
with source.

## 2. Getting a program into the machine

A machine starts at its ROM. A program gets in one of these ways:

- **A binary at an address.** `-bin prog.bin -binaddr 0x8000 -binstart 0x8000` on either
  program's command line loads the file and sets PC (`-binstart -1` leaves PC alone; `-binpage`
  puts it in a RAM page of a 128K or a Next instead of in the memory as the CPU sees it). In the
  window, Machine > Load Binary... does the same from a form; its second tab peeks and pokes
  single bytes, and its **Hot Memory** tab is a hex editor over the running machine, typed in
  as hex or as ASCII, with a list of the CPU's 64K and of the machine's RAM pages to edit in.
- **A snapshot.** `.sna`, `.z80`, `.szx` and `.zxs` load from the command line (`-snapshot`), the
  Snapshot menu, a drop on the window, or File > Open.
- **A tape or a disk**, as any other Spectrum program.
- **From VS Code.** DeZog loads the program itself when its session starts, from the launch
  configuration (section 8). The machine is then started with nothing loaded.

A good habit for a program under development: assemble it, start the machine held at the
entry (section 8's `-dzrp-break`, or the debugger's `break main` then Machine > Reset), and
have the debugger stop there before the program's first instruction.

## 3. Symbols

Everything is easier with names. `sym FILE` in the debugger (or `sym` in a script, or a symbol
file dropped on the window) reads a symbol file into the machine's table, the format found from
the file: a zenas or pasmo `.sym`, a CSpect map, an sjasmplus `--sym` file or a z88dk `.map`.
(File > Open reads one too, and so does a drop with the debugger open.) After it a name can be
typed wherever a command takes an address, a disassembly has `name:`
before an instruction that has a name and names in place of numbers where it jumps, calls, reads
or writes, and the Watches window shows a variable by its name. A name comes before a number:
with a symbol `face`, `break face` is the symbol and `break $face` the address. `sym` alone
counts the names, more files add to the table, `sym -` forgets it. Each machine has its own.

For DeZog the file is different: DeZog reads an sjasmplus SLD, which carries the source lines as
well, so a breakpoint can be set on a line of the `.asm` (section 8). zenas writes it with
`--sld`, zendis with `--sld` as well, beside a listing that stands in for the source.

With zenas, one command writes both:

```sh
zenas assemble prog.asm prog.bin --sld --sym
```

## 4. The debugger in the window

`Alt+D` (Option+D on a Mac), or Help and Tools > Developer > Debugger, opens the debugger on the
front machine; the same closes it, and so does typing `quit`. While it is open the machine is
paused and the debugger drives it; the picture stays as it was. In a window of several machines
it hides the dock, which it cannot share the window with (the Watches window can, and does).

The three buttons at the top are shortcuts for commands and leave in the transcript what typing
them leaves: **Run** (`run`), **Step into** (`step`) and **Reset** (`reset`). The rest is typed.
The text is in the font chosen in Preferences when that is a monospaced one, and in Sinclair
Narrow when it is not; the disassembly and the memory dumps are lightly coloured, the room between
lines can be widened, and how long a `run` goes on with nothing to stop it is set, in
Preferences > Debugger. A Spectrum Next's code is disassembled as Z80N, every other model's as
Z80.

### The commands

| command | what it does |
|---|---|
| `break ADDR`, `break`, `break -ADDR` | arm a breakpoint at ADDR, list them, remove one |
| `watch ADDR`, `watch`, `watch -ADDR` | arm a watchpoint on the byte at ADDR (a run stops when it changes), list, remove; ADDR may be `PAGE:ADDR` |
| `step [N]`, `s` | execute N instructions, 1 by default; a CALL is followed into the routine |
| `run`, `r`, `continue` | run until a breakpoint, a watch, a stop condition, HALT, or the run budget |
| `run [to] ADDR` | run until PC reaches ADDR |
| `regs` | the registers |
| `mem ADDR [LEN]`, `mem ADDR..END` | a hex and ASCII dump, 64 bytes by default; ADDR may be `PAGE:ADDR` (below) |
| `dis [ADDR] [N]`, `u` | disassemble N instructions, 8 by default, from PC when no address |
| `set REG VALUE`, `set (ADDR) VALUE` | write a register, or a byte of memory |
| `sym FILE`, `sym`, `sym -` | read a symbol file; count the names; forget them |
| `view ADDR [TYPE] [as NAME] [in GROUP]` | show a variable in the Watches window (section 5) |
| `view`, `view -NAME`, `view -` | list the views with their values; remove one; remove all |
| `stop NAME OP VALUE`, `stop NAME changes` | stop a run when a variable compares so, or changes (section 6) |
| `stop`, `stop -NAME`, `stop -` | list the stops; remove one; remove all |
| `reset` | reset the machine, as Machine > Reset |
| `info` | the target, PC, cycles, and what is armed |
| `help`, `?` | the list |
| `quit`, `q` | close the debugger |

Addresses are `$hhhh` or `0xhhhh` in hexadecimal, `#ddd` in decimal, a bare token in hexadecimal,
or a symbol's name. Types for `view` are `u8`, `u16` or `u32` with `dec`, `hex`, `bin` or `bcd`;
`asciiz`; `pascal`; `char N`.

### Paged memory

On a 128K, +2, +2A or +3, and on a Next, an address can name a RAM page as well: `PAGE:ADDR`,
the page in hexadecimal like an address (`$` and `0x` the same, `#` for decimal: a 16K bank 0 to 7,
or an 8K page 0 to DF on a Next, 224 of them) and the offset in it as any address is written. The
machine says how big its pages are, and the offset is checked against that: `3:2000` is in a
128K's bank 3 and is past the end of a Next's page 3. A `mem` that runs over the end of a page
goes on into the next, each row labelled with the page it is in (`3:3FF8`, then `4:0000`) and a
note where the last page ends; `dis` stops at the end of its page; and a view that would straddle
it (`view 3:3FFF u16`) is refused rather than read as part of the next page or as padding. The
loaders read the page the same way: `-binpage 20 -binaddr 0010`, `-binaddr 20:0010` and the `bin`
script verb's `bin f.bin 20:0010` are one load. `mem 3:0000 64` dumps the start of bank 3 whether or not it is paged
in; `dis 6:0100 12` disassembles code in bank 6; `set (3:0100) 5` writes it; `view 7:1FF0 u16 as
lives` shows a word of bank 7 in the Watches window and follows it there, not whatever the CPU
has at that address now; `watch 3:0200` stops when that byte of bank 3 changes, through
whichever address the program writes it at; `stop` works on such a view as on any other. The
offset of a page is written as it is, `3:0100`, not as the CPU's address. A `break` is on the
memory as the CPU sees it (a program runs where it is paged in), so `break 3:0100` is refused.
The page is checked against the machine: a 48K has none. Scripts take the same form in
`wait-mem`, `expect-mem` and `dump-mem` (section 10); the Hot Memory tab (section 2) edits the
same pages with the mouse.

A run that ends because nothing stopped it says so: the run budget (Preferences > Debugger, 20
million instructions by default) is there so that `run` on a program that never stops still
gives the debugger back; `run` again carries on.

## 5. The Watches window

`Alt+W` (Option+W), or Help and Tools > Developer > Watches, shows the Watches window or sends it
away; showing a variable, or a stop condition coming true, shows it too. It floats over the
picture, whether the debugger is open or the machine is running, and reads its variables from the
machine every frame. Drag it by its title (it snaps to the window's edges); the bar at its corner
makes it small, the cross sends it away with the variables kept; the wheel scrolls it.

Variables are in groups, folded and unfolded by a click on the heading. A click on a variable's
type opens a menu that changes it -- a number of 8, 16 or 32 bits (low byte first) in decimal,
hexadecimal, binary or BCD; text that ends at a zero byte (ASCIIZ), that has its length in its
first byte (Pascal), or of a fixed number of characters (a C array of char); and **Remove**.

Variables are added in the debugger, by address or by name:

```
view score u32 bcd in Player
view 5C78 u16 as frames
view RESULT u8
view -frames
```

The same command on a view there already changes what it mentions. A view made from a name
follows the name: when a rebuilt program's symbol file moves the name, the view moves with it.
The views are each machine's own and last until the program is closed.

The group **Remote Debugger** is the client's: watchpoints a DeZog or another DZRP client adds
to the machine appear there, read like the others (section 8).

## 6. Breakpoints, watchpoints and stops

Three ways to stop a run, from the coarsest:

- **A breakpoint** (`break ADDR`) stops before the instruction at ADDR executes.
- **A watchpoint** (`watch ADDR`) stops after any write that changes the byte at ADDR.
- **A stop condition** on a variable (`stop NAME OP VALUE`, `stop NAME changes`) stops a run when
  the variable, read as the type its view gives it, compares so to the value, or changes. OP is
  `==`, `!=`, `<`, `>`, `<=`, `>=`, or the words `eq`, `ne`, `lt`, `gt`, `le`, `ge`. The stop is
  said in the transcript and marked on the variable's row in the Watches window, and reopens the
  debugger if it had been closed; the window's type menu arms and clears one too.

`HALT` stops a run as well, and so does the run budget. `info` lists what is armed.

They hold the machine while it runs free, too, not only under the debugger's `run`: a
breakpoint, a watchpoint or a stop condition armed in the debugger, by a script or by DeZog
stops the machine in whichever frame it fires, with its interrupts and its keys as they were,
and the debugger opens on it and says why. Closing the debugger lets the machine go on from
there. (The run budget is `run`'s alone; a free-running machine has none.)

## 7. zendbg, the command-line debugger

`zendbg` is the same debugger on a machine with no window: it builds one headless machine (48K or
128K), reads commands from standard input and answers on standard output. It is for a terminal, and
for a pipe -- a file of commands is a test of a routine.

```sh
go build ./cmd/zendbg
./zendbg -model 48k -bin prog.bin:8000          # the binary at 0x8000, PC left alone
> sym prog.sym
> break main
> set PC main
> run
> regs
> quit
```

`-bin FILE:ADDR` loads a binary (ADDR in hexadecimal) without touching PC; `-romdir` names where
ROMs are looked for before the embedded ones. The commands are those of section 4.

## 8. Debugging from VS Code with DeZog

[DeZog](https://github.com/maziac/DeZog) is a Z80 debugger for VS Code: breakpoints on source
lines, stepping, registers, memory, disassembly, a call stack, and a watch pane, in the editor.
It talks to an emulator over DZRP, a small socket protocol, and ZenZX serves it: `-dzrp on` opens
one port per machine (14000, then 14001 and so on), and a DeZog session attached to a port debugs
that machine. DeZog connects through its `cspect` remote type, which is the socket flavour of
DZRP; nothing of CSpect is involved, and no plugin of ZenZX's runs in VS Code.

### The workflow

Three commands, once per project:

```sh
zenas assemble prog.asm prog.bin --sld     # prog.bin and prog.sld
zenzx -dzrp on -dzrp-config-dir .          # writes .vscode/launch.json, then exits
zenzx -dzrp on                             # serves; the machine waits at its entry
```

Then in VS Code, with the DeZog extension installed: open the folder, choose "ZenZX machine 1"
in the Run dropdown, F5. DeZog connects, loads `prog.bin` into the machine itself, sets PC, and
stops at the entry. Set a breakpoint on a line of `prog.asm`, continue, and the machine stops
there: the line is shown, the registers, the memory, the call stack from the program's own
stack. Edit, reassemble, Restart in VS Code, and the new program is loaded again.

Continue runs the machine as the machine runs, frame by frame with its interrupts and its keys,
so a program that waits on the frame interrupt (`HALT`, a `FRAMES`-counting loop) runs under
the debugger as it does without it; Step runs the one instruction. Pause in VS Code holds it
wherever it is.

On a 128K or a Next, DeZog's Memory Banks pane and its long addresses (a breakpoint is "this
address in this bank") follow the machine's paging as it is: ZenZX reports what each slot holds
now, not the model's reset layout -- a 128K's four 16K slots (a RAM bank by its number, a ROM
as 8 plus its number, the +3's all-RAM modes included), a Next's eight 8K slots (the ROM slots
as 254 and 255). A breakpoint set in a bank the program pages in later is matched when it is
hit. The memory and disassembly views are the CPU's 64K as paged at that moment, as DeZog reads
them (it does not use the bank-read command); for a bank that is paged out, ZenZX's own
debugger has `PAGE:ADDR` (section 4).

From the window the same: Help and Tools > Developer > **Write DeZog config...** writes the file
into the project folder chosen in a browser, **Open in VS Code...** writes it and opens the
folder in a new VS Code window, and **Copy DeZog config** puts the text on the clipboard for
pasting. `-dzrp-config` prints it. The three rows need the server: they are disabled while
nothing serves DZRP, which is the case for a program started without `-dzrp on` -- from an
installer's shortcut, say -- until Developer > **Start DeZog server** starts it on the running
machines (the machines go on running; `-dzrp-break`'s hold at the entry is the flag's alone).
**Stop DeZog server** closes the ports again.

### The launch configuration

`-dzrp-config-dir DIR` merges one configuration per running machine into
`DIR/.vscode/launch.json`: its own entries from an earlier run are replaced (they are named
`ZenZX machine N (model)`), and every other entry in the file -- another extension's, your own --
is kept exactly as it is, comments included. When the folder holds exactly one `.sld`, the
configuration is complete: the SLD, the `.bin` of the same name, the lowest label as the entry
point, and the highest label with `stack` in its name as the top of the stack. Otherwise those
four are placeholders with a comment each. The keys, for editing by hand:

| key | what it is |
|---|---|
| `cspect.hostname`, `cspect.port` | where the machine's listener is (`-dzrp-host`, `-dzrp-port`) |
| `sjasmplus: [{path}]` | the SLD: labels and source lines |
| `loadObjs: [{path, start}]` | the binary DeZog loads into the machine, and where |
| `execAddress` | PC after loading, a label or an address |
| `topOfStack` | the label of the stack's top, so the call stack ends where the program's stack begins |
| `load` | instead of `loadObjs` and `execAddress`: a `.sna` or `.z80`, loaded whole, registers and all |
| `startAutomatically: false` | stay stopped at the entry until Continue or Step |

### What the machine does meanwhile

With `-dzrp on` the machine is held at its entry (`-dzrp-break`, on by default) so the debugger
reads a still PC; DeZog's Continue and Step drive it from there. `-dzrp-break=false` lets it run
free under the debugger instead, for attaching to a program already running. While DeZog is
attached, the window's own debugger and Watches window still work on the same machine: a
breakpoint set in VS Code stops the machine for both, and a watchpoint DeZog adds shows in the
Watches window under **Remote Debugger**.

### What DeZog shows, and what it does not

Everything DeZog's `cspect` remote type offers works against ZenZX: breakpoints (including
conditional ones and ASSERTIONs in the source, which DeZog evaluates itself), stepping over,
into and out, registers and their editing, memory views and editing, disassembly, the call
stack, the Watch pane (expressions DeZog evaluates by reading memory), loading a binary or a
snapshot. Two things that remote type switches off in DeZog itself, whatever the server offers:
WPMEM watchpoints from the source, and saving and restoring the machine's state from DeZog.
Watchpoints are set in the window's debugger or in a script instead.

### Two machines

DeZog runs one session per VS Code window. To debug two machines of a `-multi` run at once, open
the project in two windows and pick a different configuration in each; the written
`launch.json` has one per machine, on consecutive ports.

### When it does not connect

`-dzrp-log` writes every command received and every reply and notification sent, with its name
and bytes, to the terminal: the first thing to read when a session fails. The listener is on
localhost unless `-dzrp-host` says otherwise. "DeZog is already active" in VS Code means a
session is running in that window already: stop it, or use another window. A launch that fails
before connecting is a file DeZog could not find: the paths in the configuration are relative to
the project folder, and DeZog checks them first.

## 9. Several machines

`-multi 2:48k,128k` runs two machines in one window, each with its own debugger, Watches window
and, with `-dzrp on`, its own port. The debugger opens on the front machine; `Alt+D` on another
machine debugs that one, its transcript and views kept apart. The same program on two models,
each under its own DeZog window, is the way to see where their behaviour parts -- by hand today;
a lockstep mode that stops both at the first instruction where they differ is proposed in
`docs/proposals/lockstep.md`.

### Worked examples

`examples/debugging/` in the source, and `zenzx-<version>-debugging-examples.zip` on a release,
hold seven small programs made for this manual: nested calls and the call stack, a `HALT` loop
that proves the interrupt comes under Continue, calculations with known answers to watch,
three attribute-only pictures and animations with stop conditions on their variables, and
`curvebank/`, a 128K program that keeps forty animation frames in banks 1, 3, 4, 6 and 7, to
debug with `PAGE:ADDR` and a watch on a byte of a bank. Each
folder has the source, the `.bin`, the `.sld` and `.sym`, a ready `.vscode/launch.json`,
scripts that use the debugger, screenshots, and a README of exactly what to expect.

## 10. Scripts and the headless program

`zenzx-headless` runs a machine with no window: `-frames N`, screenshots, and a `.zen` script
that presses keys, waits for the screen or memory to say something, and checks memory by
symbol name (`sym prog.sym`, then `wait-mem score >= 100`, `expect-mem lives == 3`,
`dump-mem score 16 score` to print a value). `bin` loads a binary at an offset into the run,
`snapshot-save` writes the machine's state at that moment to a snapshot, to be loaded in the
window and looked at with the debugger; `shot` with `zoom=N` enlarges a capture for looking at
sprites, and `gif` records a stretch of the run as an animated GIF (the `curvebank` example makes
its 2-second loop that way). It is the tool for a repeatable check of a program's behaviour, and it serves DZRP too:
`zenzx-headless -dzrp on -frames 0` is a machine for DeZog with no window at all.
[headless.md](headless.md) and [zenscript.md](zenscript.md) have the flags and the verbs.

A script has the debugger too, on the machine's one engine, so what it arms is what the window
shows and the other way round:

- `debug <line>` runs one debugger command as typed in the window (section 4): `debug break
  collide`, `debug stop lives < 3`, `debug regs`, `debug mem sprites 32`, `debug dis main 12`,
  `debug set a 0`. Results -- `regs`, `mem`, `dis`, `info` -- are printed whatever `-quiet` says,
  like `dump-mem`'s. `debug step` and `debug run` drive the CPU on the spot, as the window's
  buttons do, and leave the machine held where they end; `debug run` has no frame interrupts,
  so a program waiting on one (`HALT`) is not run that way but with the next verb.
- `wait-stop [timeout]` is a barrier: the timeline waits, with the machine running as it runs
  in the window, until a breakpoint, a watchpoint or a stop condition stops it; then the stop
  and the registers are printed and the machine stays held. Default timeout 5 seconds, a
  counted failure when it passes.
- `resume` lets a held machine run again from where it stopped.

```
0    sym        game.sym
0    debug      break collide
wait-stop  10s
0    debug      regs
0    dump-mem   lives 8 lives
0    resume
```

In the window, the debugger's `script FILE` runs a `.zen` against the machine it is attached
to: the panel closes so that the machine runs, and the stop the script waits for is reported in
the transcript when the debugger is opened again, with the machine held at it. A script started
that way is the same script, with the same verbs, as `-script` gives the first machine.

Two more ways to drive a program from outside:

- **The link** (`-listen`): a TCP port per machine through which bytes reach a program on it
  by I/O ports 16384 and 16385, with a handshake -- a test harness on the host talking to the
  routine under test on the machine. [link.md](link.md).
- **An RZX recording**, made in another emulator, plays back a session with its input, so a
  run is the same every time: a bug that depends on what was pressed when is reproduced from
  the recording, with the debugger open. ZenZX plays `.rzx` files and does not write them; the
  manual's RZX section has the details.

## 11. Looking at the machine

Besides the debugger's `regs`, `mem` and `dis`:

- **Run Diagnostics** (`F3`, Snapshot > Run Diagnostics): a scrollable report of the machine as
  it is, in sections -- Machine (model, state, frames and cycles run), CPU (the registers, the
  flags, interrupts, and which ROM routine PC is near), Memory (the paging), Stack, Tape,
  Floppy disk and SD cards where the machine has them, Checks (what should hold and does not),
  and a Next's CPU and memory, picture and devices in three more.
- **Hardware logs**, to the terminal: `-divmmc-debug` logs the DivMMC's mapping and the SD
  card's commands and replies, `-nextreg-log 07,12` logs writes to those NextREG registers,
  `-debugfdc` the floppy controller. Off by default.
- **The wire**: `-dzrp-log` logs every DZRP command, reply and notification with its bytes.

## 12. Keeping a session

A snapshot (Snapshot > Save As, `.zxs`, `.sna` or `.z80`) keeps the machine; a multisnapshot
(`.zms`) keeps every machine of a `-multi` window with its layout, so a two-machine comparison
is put down and picked up as one file. What is not yet kept is the debugger's own state --
breakpoints, views, the symbol table and which file they came from: those are each run's, and
are set again from the symbol file and the transcript. The Watches views do survive while the
program runs: closing and reopening the debugger, switching machines, sending the window away.

## 13. Your own tools

Everything a DeZog does, a program of your own can do:

- **The DZRP client in Go**, `pkg/dzrpclient`: the whole protocol, written against DeZog's
  own, with typed results -- registers, memory, ports, breakpoints, watchpoints, continue and
  the stop notification, the machine's state. A test can drive a machine the way DeZog does,
  over a socket, from a Go test. The transport's own tests are this client against real
  machines.
- **DZENRP**, the extension of DZRP a client may use over the same socket (off with
  `-dzrp-plain`): list the running machines and select one, read a machine's model, ports and
  counts, and read its symbol table -- so one connection serves a whole `-multi` window, where
  a stock DeZog needs one per machine. `docs/proposals/dzenrp.md` has the commands; DeZog does
  not speak it yet.
- **The engine in Go**, `pkg/debug`, for a program that has ZenZX as a library: the same
  breakpoints, watches, views and stop conditions on a machine of its own, with no socket in
  between (`zendbg` is a hundred lines over it).

## 14. Flags and settings

| flag | both programs | what it does |
|---|---|---|
| `-bin FILE`, `-binaddr A`, `-binstart A`, `-binpage P` | yes | load a binary at an address, set PC, or into a RAM page |
| `-dzrp on` | yes | serve DZRP, one port per machine |
| `-dzrp-port N` | yes | the first port, 14000 by default |
| `-dzrp-host H` | yes | the interface, 127.0.0.1 by default |
| `-dzrp-break` | yes | hold a served machine at its entry (on by default; `=false` to run free) |
| `-dzrp-log` | yes | log every DZRP command and reply |
| `-dzrp-config` | yes | print the launch.json and exit |
| `-dzrp-config-dir DIR` | yes | write it into `DIR/.vscode/launch.json` and exit |
| `-dzrp-plain` | yes | advertise plain DZRP, the DZENRP extension off |
| `-vscode CMD` | window | the command Open in VS Code... runs, for this run |
| `-escape MODE` | window | what Escape does, including closing the debugger |
| `-divmmc-debug`, `-nextreg-log REGS`, `-debugfdc` | yes (`-debugfdc` window) | hardware logs to the terminal |
| `-listen N` | yes | the link: a TCP port per machine into a program on it |

| setting (`settings.json`, Preferences > Debugger) | what it is |
|---|---|
| `debuggerColours` | `mocha`, `macchiato`, `frappe` or `off`: the transcript's colouring |
| `debuggerLineGap` | 0 to 10 pixels between the transcript's lines |
| `debuggerRunBudget` | 1 to 100 million instructions before `run` stops by itself |
| `vscodeCommand` | the command Open in VS Code... runs: `code`, or a path, or a command with its own flags for a VS Code instance of its own; edited in the file |

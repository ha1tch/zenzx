# Lockstep: two machines, one program, the first instruction where they differ

Updated: 2026-11-29

A proposal for the workflow after the happy path of [dezog-server.md](dezog-server.md): a
developer runs the same program on two machines in one ZenZX -- two models, two ROMs, two builds
of the program, or two revisions of the emulator's own machine implementation -- and wants the
exact point where their behaviour parts. Today the two machines are served to two debuggers and
each is debugged on its own; the comparison is the developer's, by eye, breakpoint by
breakpoint. This note says what ZenZX adds so the comparison is the machine's, and where a
debugger comes in.

## 1. What is being compared

Two machines run the same instruction stream until they do not. "The same" is decided per
instruction, before it executes, on a chosen set of things:

| what | why it is in the set | cost per instruction |
|---|---|---|
| PC | the stream itself: a different PC is a different path taken | nothing |
| the registers (AF BC DE HL IX IY SP, the alternates, I R IM, IFF1/2) | a different value that has not yet changed the path | a 26-byte compare |
| chosen memory ranges (the program's variables, the screen, a buffer) | a different write that will change the path later | the range's size |
| the port writes made by the instruction | an I/O difference (border, paging, sound) invisible in memory | nothing: they are logged anyway |
| the cycle count since the last common point | contention and model timing: the same stream, a different speed | nothing |

Not in the set by default: R (differs with refresh timing between models), the full 64K, the
cycle count (a 48K and a 128K differ by design). Each is one word to switch on.

## 2. How the two run

`-multi` already runs the machines one frame each in turn. Lockstep is finer: one instruction
of A, one of B, compare, repeat -- the debug engine's `Step` on each machine's view, which
exists (`pkg/debug`, used by the HUD's `step`). The frame loop runs the pair that way while
lockstep is on, instead of calling each machine's frame.

The comparison runs between the two steps; when it finds a difference it stops both machines at
the instruction they were about to execute, records what differed and how far from the start
(instructions, cycles), and reports it:

- to each machine's own debugger session as a stop with reason "other" and the text of the
  difference (`NTF_PAUSE 255 "lockstep: PC 802B vs 802E after 10 231 instructions; HL 0034 vs
  0041"`), so a DeZog on each port shows its machine stopped at that line;
- to the HUD of the front machine as the same text, with the Watches window showing the
  compared variables of both machines side by side (section 4).

Every difference is a stop; the developer continues, and the next difference stops again. The
first stop is the one that matters: everything after it is consequence.

Two machines that are not in the same place to begin with (one booted a different ROM, one is
held at entry) are synchronised first: lockstep starts from a common point the developer names
-- a breakpoint both reach (`main`), after which both are stepped from there -- or from a
snapshot loaded into both.

## 3. What the developer does

```sh
zenas assemble prog.asm prog.bin --sld
zenzx -multi 2:48k,128k -dzrp on -dzrp-config-dir .      # one window per machine in VS Code
```

Then, in the HUD of either machine, or over DZENRP:

```
lockstep on                     # pair this machine with the other one
lockstep from main              # both run free to main, then step together
lockstep compare regs mem RESULT..RESULT+8 ports   # the set; regs and ports are the default
run                             # both run; the first difference stops both
```

A DeZog on each port sees its machine stop with the lockstep text in its console and the line
in its editor; the HUD's Watches window shows A's and B's values of each compared variable with
the differing ones marked. `lockstep off` returns the machines to running one frame each.

The same with two revisions of the program: machine 1 loads `prog_old.bin`, machine 2
`prog_new.bin`, each from its own launch configuration (`-dzrp-config-dir` fills the one `.sld`
of the folder; with two, the developer names them), and lockstep compares from `main`. PC
differs at once if the code moved, so for this case the set is `mem` and `ports` only: what the
program does to the machine, not where its instructions are.

## 4. What it needs

| piece | where | state |
|---|---|---|
| per-instruction stepping of two engines in turn, under the frame loop | `pkg/debug` Step; the entry points' loops | Step exists; the paired loop is new |
| the comparison: a `lockstep` package with the set, the compare, the report text | new, `pkg/lockstep` | new |
| the stop delivered to both DZRP sessions | `pkg/dzrp` `sendPause` with reason 255 and text; the session already has it | wiring only |
| the HUD command `lockstep` and the two-machine Watches rows | `pkg/debugcmd`, `watches_gui.go` | new; the Watches window already shows groups, so "A" and "B" are two groups of the same names |
| DZENRP: `lockstep` as a command (56) so a client can set it, and the stop's text in the notification | `docs/proposals/dzenrp.md` section 2 | new, after the upstream work |
| a test: two 48Ks, one byte of ROM different, the stop lands on the instruction that reads it | `lockstep_test.go` | new |

Nothing of this needs DeZog to change: each DeZog sees its own machine stop with a reason text,
which it shows. The comparison and its report live in ZenZX, where both machines are.

## 5. Beyond two

The same compare with N machines (one reference, N-1 compared to it) is the same loop; the
report names the machine that differs. A recording of a run (the time machine, when it exists)
compared against a live machine is the same compare with one side read from the record. Both
are later; two live machines is the case asked for.

# ZenZX debugging examples

Seven small Z80 programs to debug on a ZenZX machine from VS Code with DeZog, from ZenZX's own
debugger, or from a `.zen` script. Each folder holds the source, the assembled `.bin`, a `.z80`
snapshot of the program ready to run, the
`.sld` DeZog reads and the `.sym` ZenZX's debugger and scripts read, a ready `.vscode/launch.json`,
one or two scripts, and screenshots where the program draws something.

| Folder | What it does | Debugging it shows |
|---|---|---|
| `nested/` | CALLs three deep on a stack of its own, adding 7 to `RESULT` three times | the Call Stack, step over/into/out, a breakpoint in the innermost routine |
| `haltloop/` | `EI; HALT; JP` -- the smallest loop that needs the frame interrupt | that Continue runs the machine with its interrupts: the breakpoint after `HALT` is reached |
| `sums/` | 1+...+100, 123x45, Fibonacci, squares, a checksum, once a frame | watches with known answers (5050, 5535, ...) and a counter ticking at 50 Hz |
| `attrplot/` | attribute-only picture: colour bands, a chequerboard, a bouncing cell | stop conditions on a variable (`bounces == 2`), memory at 0x5800, screenshots |
| `attranim/` | attribute-only animation: rolling rainbow stripes, pulsing BRIGHT | a stop on `phase`, changing `speed` from the debugger, the cost of a redraw |
| `attrball/` | a three-colour ball on integer physics, four table-driven shapes, bouncing off floor and walls | stops on `shape`, `run to loop` to finish a frame before a picture, a breakpoint a frame in `physics`; its debug artifacts in `attrball/debug/` |
| `curvebank/` | a **128K** program: 40 frames of an animated curve, rendered into a one-third offscreen buffer from tables Python made, stored in banks 1, 3, 4, 6, 7 (eight thirds each, the banks full) and played back at 20 frames a second | `PAGE:ADDR` memory (`mem 3:1800`, `watch 3:1800`, `expect-mem 7:3FE0`), the bank in `bankm` while a frame is copied, checks that every third is in its bank, DeZog on a 128K, and the `gif` script verb (`curvebank/debug/curvebank.gif`); its debug artifacts in `curvebank/debug/` |

`zenzx-six-machines-grid.png` is all six at once: `zenzx -multi 6:48k,48k,48k,48k,48k,48k
-layout grid -dzrp on -dzrp-break=false`, each machine then given its program over its own
DZRP port the way DeZog loads one (WRITE_MEM, SET_REGISTER PC, CONTINUE). The three top
machines (nested, haltloop, sums) print their source file's name on the top line and nothing
else (`print_name`, the ROM's character set copied into row 0); the three below are the
attribute pictures.
Each folder's `*-dezog.png` is VS Code stopped in that program from the folder's own
`launch.json`.

## The same steps for each

Build (zenas 0.16.2 or later: `--sld` is DeZog's file, `--sym` is ZenZX's):

    zenas assemble prog.asm prog.bin --sld --sym

Run it from the snapshot (`prog.z80`: the program loaded at 0x8000, PC at `main`, SP at the
stack label; the 128K one for `curvebank/` is a 128K
snapshot):

    zenzx -snapshot=prog.z80             # the 128K snapshot of curvebank/ brings its model with it

The snapshots are `zenas build prog.asm --z80 --start main --sp <stack label> --model 48k`,
run in the folder (`--model 128k` for `curvebank/`); `<stack label>` is `MYSTACK` in `nested/` and
`stack_top` in the others, the address `launch.json` calls `topOfStack`. A check script runs the
same on a snapshot as on the `.bin`: `-snapshot=prog.z80` in place of `-bin=prog.bin -binaddr=0x8000`.

Debug from VS Code: start ZenZX serving DZRP, open the folder, F5.

    zenzx -dzrp on                       # the window; or zenzx-headless -dzrp on -frames 0

The folder's `.vscode/launch.json` was written by `zenzx -dzrp-config-dir .` (ZenZX's own
`Help and Tools > Developer > Write DeZog config...`): DeZog loads the `.bin` into the machine
itself, sets PC to `main` and SP to the stack label, and stops at the entry. Set breakpoints on
lines of the `.asm`, Continue, step; the Watch pane takes the labels (`total`, `x`, `phase`).
The 48K machine is assumed (`-model=48k` is ZenZX's default) except for `curvebank/`, which is a 128K
program: `zenzx -model=128k -dzrp on`, and `-model=128k` on the headless and window commands below
for it. Every program sits at 0x8000.

Debug from ZenZX's window: load the program, `Alt+D`, then `sym prog.sym` and the commands each
README lists (`view`, `stop`, `break`, `run`, `step`, `mem`, `dis`). `docs/DEBUGGING.md` in
ZenZX has the whole of it.

    zenzx -bin=prog.bin -binaddr=0x8000

Debug from a script: each folder's `*-debug.zen` arms breakpoints and stop conditions, waits for
the stop (`wait-stop`), prints registers and memory, and lets the program run on (`resume`);
`*-check.zen`, where there is one, is a plain pass/fail check of the results.

    zenzx-headless -bin=prog.bin -binaddr=0x8000 -script=prog-debug.zen -frames=400 -shot-dir=.

Every number the programs compute is recorded in its README, so a debugger that shows something
else is showing a problem.

In the ZenZX source these live in `examples/debugging/`, and a release carries them as
`zenzx-<version>-debugging-examples.zip`. They need ZenZX 0.51.1 or later (the DZRP server and
the script verbs are that release's); `docs/DEBUGGING.md` is the manual they go with.

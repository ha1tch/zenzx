# attrball

A ball of three colours (blue rim, red middle, yellow core), drawn with attributes alone,
bouncing round the screen on integer physics and changing shape: round in flight, small near
the top of its arc, squashed flat for five frames when it hits the floor, squashed tall when it
hits a wall. Tables do the work: four 7x7 shape masks of colour indices (0 is outside the ball),
a four-byte colour table, and a table of the shapes' addresses that `shape` indexes.

Physics in bytes: positions in eighths of a cell, so column = `px` / 8 and row = `py` / 8;
velocities in eighths of a cell a frame, two's complement. Every frame `vy` += 1 (gravity),
`py` += `vy`, `px` += `vx`; the floor (row 20) sets `vy` to -12, so the bounce loses nothing
and the ball goes on for ever; a wall (columns 3 and 28) negates `vx`. The centre stays in
columns 3..28 and rows 3..20, so the 7x7 box never needs clipping. The frame is erase the old
box, physics, choose the shape, draw the new box.

| Variable | Type | Value |
|---|---|---|
| `px`, `py` | u8 | the centre in eighths of a cell; starts at (48, 48), column 6 row 6 |
| `vx`, `vy` | u8 (two's complement) | `vx` 2 or 254 (-2); `vy` 244 (-12) leaving the floor, up through 255, 0, 1 ... 11 at the floor |
| `cx`, `cy` | u8 | the centre's cell as last drawn |
| `shape` | u8 | 0 round, 1 small, 2 wide (floor), 3 tall (wall) |
| `squash` | u8 | frames of squash left, 5 after a hit |
| `bounces` | u8 | first floor hit at frame 16, first wall hit (the right wall) at frame 92 |
| `frame` | u16 | frames drawn |

## The debug folder

Everything that serves debugging and is not the program is in `debug/`: the `.sld` DeZog reads
(`.vscode/launch.json` at the top points at it), the `.sym` for ZenZX's debugger and the
scripts, the two scripts, and the pictures. The source and the binary stay at the top, where
DeZog's `srcDirs` (the workspace folder) finds `attrball.asm`.

| File | What |
|---|---|
| `debug/attrball.sld`, `debug/attrball.sym` | `zenas assemble attrball.asm attrball.bin --sld --sym`, moved here |
| `debug/attrball-check.zen` | pass/fail: a floor hit by 10 s, the ball inside its box, a round frame pictured, three bounces |
| `debug/attrball-debug.zen` | stops on each shape in turn (`stop shape == 1`, `== 2`, `== 3`), finishes the frame with `run to loop` and pictures it, then a breakpoint in `draw_ball` with registers and a disassembly, then runs to six bounces |
| `debug/attrball-round.png`, `-small.png`, `-wide.png`, `-tall.png` | the four shapes, from the scripts |
| `debug/attrball-dezog.png` | VS Code stopped in `physics` from this folder's `launch.json` |

The stop on `shape` fires inside `choose_shape`, after the erase and before the draw, so a
picture taken at the stop itself is an empty screen; `debug run to loop` draws the frame first.
Run the scripts from this folder:

    zenzx-headless -bin=attrball.bin -binaddr=0x8000 -script=debug/attrball-debug.zen -frames=800 -shot-dir=debug

## DeZog

F5 (the machine serving with `zenzx -dzrp on`), then watch `px`, `py`, `vy`, `shape`, `bounces`.
A breakpoint on the first line of `physics` stops once a frame; Step Over down it shows the
gravity add, the floor compare and, on a floor frame, `vy` becoming 244. A breakpoint on
`LD (shape), A` in `cs_set` catches the shape changing; one on the `NEG` in `ph_wall` catches
the wall. The memory view at 0x5800 shows the ball as 0x48/0x50/0x70 cells in a black field.

## ZenZX's debugger

    sym debug/attrball.sym
    view px
    view py
    view vy
    view shape
    view bounces
    stop shape == 2          the next floor hit; quit, and the debugger reopens there
    run to loop              draw that frame, then look at the window
    mem 5A80 32              the floor rows' attributes

# attranim

An animation made of attributes alone: every frame each of the 768 cells gets PAPER
(x + y + phase) mod 8 -- diagonal rainbow stripes -- and `phase` advances once every `speed`
frames, so the stripes roll up and to the left. Every 64 frames BRIGHT is toggled and the whole
picture pulses. No pixel is written.

| Variable | Type | Value |
|---|---|---|
| `phase` | u8 | 0..7, one step every `speed` frames |
| `speed` | u8 | 4 at the start; `set (speed) 1` in the debugger makes it four times as fast |
| `frame` | u16 | frames drawn |
| `bright` | u8 | 0 or 0x40, flipping every 64 frames |

`attranim-frame10.png` and `attranim-frame70.png` are the headless run at those frames (the
stripes have moved, BRIGHT is on in the second); `attranim-phase7.png` is the stop at the end
of the first cycle.

The redraw is 57 T-states a cell, about 44,000 of the 48K frame's 69,888. The first version of
`draw` took 91 a cell and missed every other interrupt, so `frame` counted half the machine's
frames: `wait-mem frame u16 >= 10` matched at machine frame 21. A watch on `frame` beside
DeZog's own step count, or that script line, shows at once whether a redraw fits a frame.

## DeZog

F5, Continue: the picture rolls in ZenZX's window while `phase` and `frame` tick in the Watch
pane. A breakpoint on the `AND 7` line of `d_col` stops 768 times a frame -- step a few to see
E (x + y + phase) and A (the PAPER bits) -- then remove it and Continue. Change `speed` from
the debugger (write the byte at `speed`) and the stripes change pace without a rebuild.

`attranim-dezog.png`: stopped on the `AND 7` of `d_col` inside `draw`, Call Stack `draw < __MAIN__`.

## ZenZX's debugger

    sym attranim.sym
    view phase
    view frame u16
    stop phase == 7
    quit                reopens at the end of the first cycle
    dis draw 10
    set (speed) 1

## Scripts

`attranim-check.zen`: screenshots at frames 10 and 70 with `phase` and `bright` dumped.
`attranim-debug.zen`: views, `stop phase == 7`, `wait-stop`, a disassembly of `draw`, a
screenshot, `set (speed) 1`, `resume`, `wait-mem frame u16 >= 60`.

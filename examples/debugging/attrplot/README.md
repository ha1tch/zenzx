# attrplot

A picture made of attributes alone (0x5800, 32 x 24 bytes): row r has PAPER r/3, so eight bands
of three rows; every other cell is BRIGHT, a chequerboard; and one cell, PAPER 7 BRIGHT FLASH,
bounces around the screen one step a frame, turning at the edges. No pixel is written, so INK is
never seen.

| Variable | Type | Value |
|---|---|---|
| `x`, `y` | u8 | the marker's cell, 0..31 and 0..23; starts at (3, 5) going (+1, +1) |
| `dx`, `dy` | u8 | 1 or 0xFF (-1) |
| `bounces` | u8 | one more at every edge: 1 at frame 19 (y had reached 23), 2 at frame 30 (x at 31) |
| `frame` | u16 | frames drawn |
| `under` | u8 | the band's attribute under the marker, put back before it moves |

`attrplot-frame44.png` is the headless run at frame 44, the marker at (16, 1) in the black
band; `attrplot-bounce2.png` is the stop at the second bounce, (31, 14).

## DeZog

F5, Continue, and watch `x`, `y`, `bounces` change in the Watch pane while the picture moves in
ZenZX's window. A breakpoint on the `NEG` line of `move` stops at every bounce. The memory view
at 0x5800 is the picture itself: 0x00/0x40 chequered on the first three rows, 0x08/0x48 on the
next three, and so on, with one 0xF8 where the marker is.

`attrplot-dezog.png`: stopped on the `NEG` in `move` at a wall hit, Call Stack `move < __MAIN__`.

## ZenZX's debugger

    sym attrplot.sym
    view x
    view y
    view bounces
    stop bounces == 2
    quit                reopens at the second bounce; then mem 5800 32

## Scripts

`attrplot-check.zen`: `wait-mem bounces >= 3`, dump the position, screenshot.
`attrplot-debug.zen`: views, `stop bounces == 2`, `wait-stop`, the first attribute row, a
screenshot, `resume`, `wait-mem bounces >= 4`.

# curvebank

A 128K program that keeps its animation in RAM banks. Forty frames of a moving curve are
rendered, one after another, into an offscreen buffer exactly the size of one screen third (2048
bytes, the bitmap only) and copied from there to their places in banks 1, 3, 4, 6 and 7 -- the
banks a running 128K leaves free (0 is the one paged in at 0xC000, 2 holds the program, 5 the
screen). Eight thirds fill a bank to its last byte (8 x 2048 = 16384), five banks hold the forty
frames. Then the frames are played back onto the middle third of the screen at 20 a second: 40
frames are two seconds of loop, and the loop has no seam.

![the animation, one lap](debug/curvebank.gif)

![frame 10](debug/curvebank-frame10.png)

The window running it, as the window's own recorder wrote it (one lap), and with the Watches window open:

![the ZenZX window playing the animation](debug/curvebank-gui.gif)

![the ZenZX window with the Watches window](debug/curvebank-gui-watches.png)

This is a program that has to be debugged in 128K mode: the frames are only where they should be
if the right bank was paged in at 0xC000 when each third was copied, and nothing on the screen
says so until the animation plays. The CPU sees one bank at a time; the debugger sees all of
them.

The Z80 does no arithmetic on the curves. `gen_curves.py` computes them beforehand: `curves.bin`
is the y (0..63, the row of the third) of the curve for every x of every frame, 40 x 256 bytes,
and the program only renders. A frame is: blank the buffer, draw the top and bottom rows solid,
plot each point and its mirror (63 - y), so that one curve makes a ribbon, copy the buffer into
the frame's bank, and read the bank back to make a CRC-16 of it. `crctab.bin` is the table for
the CRC, also from the script.

## Where everything is

| What | Where | Size |
|---|---|---|
| code, variables, stack | 0x8000..0x87FF (bank 2) | 0x02E9 used |
| `curves` | 0x8800..0xAFFF | 40 x 256: the curve of frame k at 0x8800 + k x 256 |
| `crctab` | 0xB000 (high bytes), 0xB100 (low bytes) | 512 |
| `BUF`, the offscreen third | 0x6000..0x67FF (bank 5, offset 0x2000) | 2048, in the screen's own bank |
| frame k | bank `bank_list[k / 8]`, offset `(k mod 8) x 0x800`, at 0xC000 + offset when paged in | 2048 |
| `frame_sum` | 0x8259, 40 words | the CRC-16 of each frame as read back from its bank |

| Frames | Bank | In the debugger |
|---|---|---|
| 0-7 | 1 | `1:0000` to `1:3FFF`; frame 3 is `1:1800` |
| 8-15 | 3 | `3:0000` to `3:3FFF`; frame 11 is `3:1800` |
| 16-23 | 4 | `4:0000` to `4:3FFF` |
| 24-31 | 6 | `6:0000` to `6:3FFF` |
| 32-39 | 7 | `7:0000` to `7:3FFF`; frame 39 is `7:3800`, its bottom row the last 32 bytes of the bank |

A third is laid out as the screen is: the byte for (x, y) is at `(y & 7) x 256 + (y >> 3) x 32 +
x / 8`, the bit `0x80 >> (x & 7)`. The top row (y = 0) is 32 bytes of 0xFF at the start of a third
and the bottom row (y = 63) 32 bytes of 0xFF at offset 0x7E0 -- the quickest way to see that a
bank holds what it should.

| Variable | Type | Value |
|---|---|---|
| `built` | u8 | frames stored so far, 0..40; the frame being built is `built` |
| `shown` | u8 | the frame on the screen, 0..39; moves one every 2 or 3 interrupts |
| `tick`, `step` | u8 | interrupts since the last step; steps taken. `pace` = 2, 3 is how many a step takes, `step` bit 0 picks: 2.5 on average, 20 a second |
| `bankm` | u8 | the last byte written to port 0x7FFD: 0x10 (ROM 1, bank 0) between frames, 0x11 while frame 0-7 is being copied, 0x13 for bank 3, 0x14, 0x16, 0x17 |
| `frame_sum` | 40 x u16 | the CRCs below |
| `sum_end` | u8 | the high byte of the end of the third being summed |

The screen: the top third holds the program's name, the middle third the frame, the bottom third
a map of the banks, a row a bank and a cell a third -- blue until the third is stored, then the
bank's colour, and the frame on the screen in white.

## What a correct run leaves

The CRCs are CRC-16/CCITT-FALSE (polynomial 0x1021, start 0xFFFF) of the 2048 bytes, as
`frame_sum` holds them and `gen_curves.py` computes them. A plain sum or a Fletcher sum would
be the same for every frame -- a curve only moves a bit between bytes 32 and 256 apart -- which
is why it is a CRC.

| Bank | Frames in order | |
|---|---|---|
| 1 | 41C9 17C0 24DE 0E6D 4D03 0A21 544C 166B | frames 0-7 |
| 3 | EFDF 808F 7178 4686 0D04 965C E007 0D2C | frames 8-15 |
| 4 | DA58 5FFA D0BF E89C 038E E9E3 93C5 7910 | frames 16-23 |
| 6 | E0C1 AAB8 7711 5622 AF9A EFAE 498C CDA2 | frames 24-31 |
| 7 | 9000 9D8F 5981 534D FA2D 06CF AA8B 77A9 | frames 32-39 |

Timing, in 50 Hz frames from the start of a headless run: `built` reaches 40 at frame 232 (a
frame costs about 5.8 frames: the render, the 2048-byte copy and the CRC), the first frame goes on
the screen at once, and `shown` is back at the same value every 100 frames.

## The debug folder

Everything that serves debugging and is not the program is in `debug/`; the source, the
binary and the data stay at the top, where DeZog's `srcDirs` (the workspace folder) finds
`curvebank.asm`.

| File | What |
|---|---|
| `debug/curvebank.sld`, `debug/curvebank.sym` | `zenas assemble curvebank.asm curvebank.bin --sld --sym`, moved here |
| `debug/curvebank-check.zen` | pass/fail, 362 checks, written by `gen_curves.py --check`: every frame's top and bottom rows, six bytes that no other frame shares, and its CRC from `frame_sum`, in banks read with `PAGE:ADDR`; the name on row 0; the animation moving; `bankm` back at 0x10 |
| `debug/curvebank-debug.zen` | a watch on `3:1800`, the byte frame 11 starts with, stops in the `LDIR` that writes it, with the registers and the banks dumped around it; then the end of the build, the last bank, the CRCs, and pictures of four frames |
| `debug/curvebank-gif.zen` | records the animation as a GIF: waits for `built == 40`, then one lap with the `gif` verb, 100 machine frames (40 frames at 20 a second), every frame, twice life size |
| `debug/curvebank.gif` | what that script writes: 512 x 384, 100 frames of 2/100 s, the 2-second loop |
| `debug/curvebank-frame00.png` ... `30.png` | frames 0, 10, 20, 30 on the screen, from the script |
| `debug/curvebank-window.png` | the window on a 128K (`zenzx -model=128k -bin=curvebank.bin -binaddr=0x8000`), the frame on the screen in white in the map |
| `debug/curvebank-gui.gif` | the ZenZX window playing one lap, from View > Screenshot > GIF: 40 frames of 5/100 s, twice life size (640 x 496) |
| `debug/curvebank-gui-watches.png` | the window with Developer > Watches open: `shown`, `tick`, `built` = 40, `bankm` = $10, and the CRCs of frames 0, 8 and 39 (`crc_frame0` = $41C9, `crc_frame8` = $EFDF, `crc_frame39` = $77A9) |
| `debug/curvebank-dezog.png` | VS Code stopped in `store_frame` on the line after the `LDIR` into bank 1 (A = 0x11, the port value: ROM 1, bank 1): the Variables pane's Memory Banks scope shows `3: C000-FFFF = BANK1`, the Watch pane `built`, `shown`, `bankm` and `frame_sum,2,3`, from this folder's `launch.json` |
| `debug/curvebank-dezog-bank1.png` | the same stop with DeZog's Memory Viewer on C000h-C05Fh and C7E0h-C7FFh: bank 1, the top row of frame 0 (FF) and the end of its third |
| `debug/curvebank-dezog-bank3.png` | the stop of frame 8, the first third of bank 3: Memory Banks says `3: C000-FFFF = BANK3`, `frame_sum` holds 41C9 17C0 24DE (frames 0-2), the bytes changed since the last stop are red |

    python3 gen_curves.py                                    # curves.bin, crctab.bin
    zenas assemble curvebank.asm curvebank.bin --sld --sym   # then move the .sld and .sym to debug/
    python3 gen_curves.py --check debug/curvebank.sym        # debug/curvebank-check.zen
    zenzx-headless -model=128k -bin=curvebank.bin -binaddr=0x8000 -script=debug/curvebank-check.zen -frames=1500
    zenzx-headless -model=128k -bin=curvebank.bin -binaddr=0x8000 -script=debug/curvebank-debug.zen -frames=900 -shot-dir=debug
    zenzx-headless -model=128k -bin=curvebank.bin -binaddr=0x8000 -script=debug/curvebank-gif.zen -frames=700 -shot-dir=debug

## DeZog

The machine is a 128K: `zenzx -model=128k -dzrp on` (the window) or `zenzx-headless -model=128k
-dzrp on -frames 0`; the `.vscode/launch.json` here is `zenzx -model=128k -dzrp-config-dir .`
with the paths filled in. F5 loads the binary and stops at `main`. A breakpoint on the line after the `LDIR` in
`store_frame` (line 236; on the `LDIR` itself DeZog stops again at every repeat of it) stops forty
times, once a frame; the registers show `A`, the value `select` just wrote to the port. DeZog is
told, at every stop, which bank is in each of the four slots: `Breakpoint hit @8146h (bank=2)` in
the picture is its reading of the slot the PC is in, and the Variables pane's Memory Banks scope
lists all four (`3: C000-FFFF = BANK1`, then `BANK3`, ...). Watch `built`, `shown`, `bankm`,
`frame_sum,2,3` (a label, a size and a count: an array of three words).

DeZog's Memory Viewer (`-mv C000 60 C7E0 20` in the Debug Console) shows the 64K the CPU sees,
so at a stop it shows the bank paged in at 0xC000 and no other; to read bank 3 while bank 1 is
in, stop where bank 3 is, or use `mem 3:1800` in ZenZX's own debugger (below). Bytes that changed
since the previous stop are red.

## ZenZX's debugger

    zenzx -model=128k -bin=curvebank.bin -binaddr=0x8000     then Alt+D
    sym debug/curvebank.sym
    view built
    view bankm
    watch 3:1800             stops when frame 11's first byte is written, whatever bank is paged in
    run                      PC in the LDIR of store_frame, bankm 0x13
    mem 3:1800 16            the byte is in, the other fifteen not yet
    mem 6000 16              the buffer it came from (also mem 5:2000)
    mem 3:1000 16            frame 10, finished
    watch -3:1800
    stop built == 40
    run
    mem 7:3FE0 32            the last 32 bytes of bank 7: the bottom row of frame 39

The same addresses work in `wait-mem`, `expect-mem` and `dump-mem` in a script (`expect-mem
3:1800 == 255`), and in the Hot Memory tab.

## Why the frames can be wrong

A frame in the wrong bank, or in the right bank at the wrong offset, plays back as the wrong
curve and nothing in the program notices. The checks are there for that: `expect-mem 3:1800 ==
255` and the rest read the bank itself, `frame_sum` says whether what is in the bank is what the
render made, and `bankm == 16` that the home bank was paged back. To see them fail, change
`bank_list` to `1, 3, 4, 6, 6` and assemble again: frames 32-39 land on top of frames 24-31, bank
7 is never written, and 48 of the checks fail.

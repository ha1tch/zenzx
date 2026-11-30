# sums

Five calculations with well-known answers, computed again every frame (`EI; HALT`), and a
counter of how many times. A watch on a result settles at once; a watch on `passes` ticks at
50 Hz. The results are wrong only if the machine or the debugger is.

| Variable | Type | Value |
|---|---|---|
| `total` | u16 | 5050 (0x13BA): 1 + 2 + ... + 100 |
| `product` | u16 | 5535 (0x159F): 123 x 45 by shift-and-add |
| `fib` | 13 bytes | 1 1 2 3 5 8 13 21 34 55 89 144 233 |
| `squares` | 15 bytes | 1 4 9 16 25 36 49 64 81 100 121 144 169 196 225 |
| `checksum` | u8 | 97 (0x61): the 13 bytes of `fib` added up, 609 mod 256 |
| `passes` | u16 | one more each frame, for ever |

## DeZog

`sums-dezog.png` is this folder's `launch.json` run in VS Code: stopped on line 60 of `multiply`
after one step from the breakpoint on `SRL A`, the Call Stack `multiply < __MAIN__`, DE = 123
(0x7B) in the Registers pane.

F5, then watch `total`, `product`, `passes` (words) and `fib` (13 bytes). A breakpoint in
`multiply` with Step Over on each line shows `HL` reach 5535 over six `SRL A` rounds (45 =
101101b). A conditional breakpoint `passes == 100` on the `JR again` line stops two seconds in.

## ZenZX's debugger

    sym sums.sym
    view total u16
    view product u16
    view passes u16
    view fib
    stop passes == 100
    quit                the window's debugger reopens when passes reaches 100

## Scripts

`sums-check.zen` is the pass/fail check: `wait-mem total u16 == 5050`, `expect-mem` on the
product and the checksum, `dump-mem` of each, then `passes >= 10`.

`sums-debug.zen` arms the three views and `stop passes == 5`, waits for it, prints the views and
the two tables, then stops in `multiply`, steps six instructions and prints the registers.

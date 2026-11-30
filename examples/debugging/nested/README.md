# nested

Nested CALLs on a stack of the program's own: `main` sets `SP` to `MYSTACK`, calls `compute`,
which calls `level1` -> `level2` -> `level3` three times (`DJNZ`), and `level3` adds 7 to
`RESULT`. Then `spin:` loops in place so an attached debugger has a stable PC.

| Watch | Value |
|---|---|
| `RESULT` (byte at 0x8034) | 0, 7, 14, 21 -- then 21 for ever |
| `SP` inside `level3` | 0x8063: four return addresses and the pushes of `compute`, `level1`, `level2` below `MYSTACK` |

## DeZog

F5 stops at `main`. Put a breakpoint on the `LD A, (RESULT)` line of `level3` and Continue: the
Call Stack pane shows `level3 < level2 < level1 < compute < main`. Step Out three times climbs
back to `compute_loop`; Continue stops in `level3` again with `RESULT` = 7. Step Over on the
`CALL compute` line of `main` runs all three iterations at once.

`nested-dezog.png`: stopped on line 51 of `level2` after Step Out from `level3`, the Call Stack
`level2 < level1 < compute < __MAIN__`. A frame named `SUB_xxxx` can appear between `level2`
and `level1` on some runs: `level1` pushed AF, and DeZog reads a pushed value that happens to
look like a return address as a frame -- a thing to know when a call stack shows a name you
did not write.

## ZenZX's debugger

    sym nested.sym
    break level3
    run                 stops at level3, RESULT still 0
    mem RESULT 1
    run                 RESULT 7
    break -level3
    view RESULT

## Scripts

`nested-debug.zen`: breakpoint at `level3`, `wait-stop`, registers, memory and a disassembly,
`resume`, a second stop, then the breakpoint removed and `wait-mem RESULT == 21`.

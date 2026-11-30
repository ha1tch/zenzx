# haltloop

    main:   LD SP, stack_top
            CALL print_name       ; "haltloop.asm" on the top line, so the screen says what runs
    loop:   EI
            HALT
    after:  JP loop

`after` is only reached when the 50 Hz frame interrupt wakes the `HALT` and the 48K
ROM's IM 1 handler at 0x38 returns. A debugger whose Continue runs the CPU without the
machine's interrupts never gets there: this is the program ZenZX's own tests use to prove that
DeZog's Continue (and a script's `wait-stop`) run real frames.

## DeZog

F5, a breakpoint on the `JP loop` line, Continue: it stops once a frame, the `R` register
rising a little each time. Step Over from `HALT` also completes, after one frame.

`haltloop-dezog.png`: stopped on the `JP loop` line under DeZog's Continue -- the interrupt
came. Step Over from there runs a whole frame (EI, HALT, the interrupt, the handler's return)
and stops on the same line again.

## ZenZX's debugger

    sym haltloop.sym
    break after
    run                 the debugger's own run has no interrupts: it ends at the HALT
    quit                closing the debugger lets the machine run; the breakpoint stops it a frame later
                        (the window's debugger opens again by itself at the stop)

## Scripts

`haltloop-debug.zen`: breakpoint at `after`, two stops a frame apart, `info`.

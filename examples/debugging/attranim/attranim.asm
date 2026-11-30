; attranim.asm - an animation made of attributes alone: diagonal rainbow stripes rolling across
; the screen. Every frame, each of the 768 attribute cells gets PAPER (x + y + phase) mod 8,
; and `phase` advances once every `speed` frames, so the stripes slide up and to the left. Every
; 64 frames BRIGHT is toggled, so the whole picture pulses. No pixel is ever written.
;
;   phase     u8   0..7, the stripe offset; one step every `speed` frames
;   speed     u8   frames between steps (4 to begin with: two stripes a second)
;   frame     u16  frames drawn so far
;   bright    u8   0 or 0x40, the BRIGHT bit of this moment
;
;   zenas assemble attranim.asm attranim.bin --sld --sym
;   zenzx -bin=attranim.bin -binaddr=0x8000            Alt+D, then: view phase; view frame u16;
;                                                      set (speed) 1  -- four times as fast
;
; A full redraw is 768 cells at 57 T-states each, about 44,000 of a frame's 69,888 (48K), so
; the picture is whole when the beam reaches it: it is drawn right after the interrupt. A first
; version took 91 a cell, 70,000 in all, and missed every other interrupt -- `frame` counted
; half the machine's frames, which a `wait-mem frame u16 >= 10` showed at once.

ATTRS           EQU     0x5800
CELLS           EQU     768

                ORG     0x8000

main:
                DI
                LD      SP, stack_top
                LD      HL, 0
                LD      (frame), HL
                XOR     A
                LD      (phase), A
                LD      (bright), A
                LD      A, 4
                LD      (speed), A
loop:
                EI
                HALT
                CALL    draw
                CALL    advance
                JR      loop

; --- draw: cell (x, y) = PAPER ((x + y + phase) & 7) | bright ------------------
; 57 T-states a cell, 768 cells: about 44,000 T-states, inside the frame.
draw:
                LD      HL, ATTRS
                LD      A, (bright)
                LD      C, A            ; C = the BRIGHT bit, OR'd into every cell
                LD      A, (phase)
                LD      D, A            ; D = y + phase, carried down the rows
                LD      A, 24
                LD      (rows), A
d_row:
                LD      E, D            ; E = x + y + phase, carried along the row
                LD      B, 32           ; columns
d_col:
                LD      A, E
                AND     7
                RLCA
                RLCA
                RLCA                    ; colour into PAPER
                OR      C
                LD      (HL), A
                INC     HL
                INC     E
                DJNZ    d_col
                INC     D
                LD      A, (rows)
                DEC     A
                LD      (rows), A
                JR      NZ, d_row
                RET

; --- advance: frame += 1; phase steps every `speed` frames; BRIGHT flips every 64 ----
advance:
                LD      HL, (frame)
                INC     HL
                LD      (frame), HL
                LD      A, L
                AND     63
                JR      NZ, a_nopulse
                LD      A, (bright)
                XOR     0x40
                LD      (bright), A
a_nopulse:
                LD      A, (speed)
                LD      B, A            ; frame mod speed == 0 ?
                LD      A, L
a_mod:
                SUB     B
                JR      NC, a_mod
                ADD     A, B            ; A = L mod speed
                JR      NZ, a_done
                LD      A, (phase)
                INC     A
                AND     7
                LD      (phase), A
a_done:
                RET

; --- data -----------------------------------------------------------------
phase:          DB      0
speed:          DB      4
bright:         DB      0
frame:          DW      0
rows:           DB      0

stack_bottom:   DS      64
stack_top:      DB      0

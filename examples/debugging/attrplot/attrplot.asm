; attrplot.asm - draws with the attribute area alone (0x5800, 32 columns x 24 rows, a byte a
; cell): eight bands of PAPER colour, a chequerboard of BRIGHT on top, and one cell that bounces
; around the screen, one step a frame, drawn as PAPER 7 BRIGHT with FLASH so that it blinks
; black and white on any band. Nothing is written to the pixel area (every pixel is 0, so INK is
; never seen): the picture is the attributes themselves.
;
;   x, y      u8   where the bouncing cell is (column 0..31, row 0..23)
;   dx, dy    u8   its direction, 1 or 0xFF (-1)
;   frame     u16  frames drawn so far
;   bounces   u8   how many times it has hit an edge
;
;   zenas assemble attrplot.asm attrplot.bin --sld --sym
;   zenzx -bin=attrplot.bin -binaddr=0x8000      (the window shows it moving; Alt+D, then
;   view x; view y; view bounces; stop bounces == 10)
;
; Each frame: wait for the interrupt (EI; HALT), restore the cell under the marker, move it,
; bounce at the edges, draw the marker (PAPER 7, BRIGHT, FLASH; what was there is kept in `under`).

ATTRS           EQU     0x5800
COLS            EQU     32
ROWS            EQU     24

                ORG     0x8000

main:
                DI
                LD      SP, stack_top
                CALL    paint_bands
                LD      HL, 0
                LD      (frame), HL
                XOR     A
                LD      (bounces), A
                LD      A, 3
                LD      (x), A
                LD      A, 5
                LD      (y), A
                LD      A, 1
                LD      (dx), A
                LD      (dy), A
                CALL    cell_address    ; what is under the marker's first cell
                LD      A, (HL)
                LD      (under), A
loop:
                EI
                HALT
                CALL    restore_cell
                CALL    move
                CALL    draw_marker
                LD      HL, (frame)
                INC     HL
                LD      (frame), HL
                JR      loop

; --- the background: row r has PAPER r/3 (eight bands of three rows); every other cell BRIGHT
paint_bands:
                LD      HL, ATTRS
                LD      D, 0            ; row
pb_row:
                LD      A, D
                LD      B, 0
pb_div:
                SUB     3               ; band = row / 3
                JR      C, pb_got
                INC     B
                JR      pb_div
pb_got:
                LD      A, B            ; band 0..7
                RLCA
                RLCA
                RLCA                    ; PAPER = band, INK 0
                LD      C, A
                LD      E, 0            ; column
pb_col:
                LD      A, D
                ADD     A, E
                AND     1               ; (row + column) odd: BRIGHT
                RRCA
                RRCA                    ; bit 0 -> bit 6
                OR      C
                LD      (HL), A
                INC     HL
                INC     E
                LD      A, E
                CP      COLS
                JR      NZ, pb_col
                INC     D
                LD      A, D
                CP      ROWS
                JR      NZ, pb_row
                RET

; --- HL = the attribute cell at (x, y) ----------------------------------------
cell_address:
                LD      A, (y)
                LD      L, A
                LD      H, 0
                ADD     HL, HL
                ADD     HL, HL
                ADD     HL, HL
                ADD     HL, HL
                ADD     HL, HL          ; y * 32
                LD      A, (x)
                LD      E, A
                LD      D, 0
                ADD     HL, DE
                LD      DE, ATTRS
                ADD     HL, DE
                RET

; --- put the band's own attribute back where the marker was ------------------
restore_cell:
                CALL    cell_address
                LD      A, (under)
                LD      (HL), A
                RET

; --- move one step, turning round at the edges -------------------------------
move:
                LD      A, (x)
                LD      B, A
                LD      A, (dx)
                ADD     A, B
                CP      COLS
                JR      C, mv_x_ok      ; 0..31 stays; 32 or 255 (-1) has hit an edge
                LD      A, (dx)
                NEG
                LD      (dx), A
                LD      HL, bounces
                INC     (HL)
                LD      A, B            ; stay put this frame
mv_x_ok:
                LD      (x), A
                LD      A, (y)
                LD      B, A
                LD      A, (dy)
                ADD     A, B
                CP      ROWS
                JR      C, mv_y_ok
                LD      A, (dy)
                NEG
                LD      (dy), A
                LD      HL, bounces
                INC     (HL)
                LD      A, B
mv_y_ok:
                LD      (y), A
                RET

; --- the marker: PAPER 7, BRIGHT, FLASH (blinks black/white); remember what was there
draw_marker:
                CALL    cell_address
                LD      A, (HL)
                LD      (under), A
                LD      A, 0xF8         ; FLASH, BRIGHT, PAPER 7, INK 0
                LD      (HL), A
                RET

; --- data -----------------------------------------------------------------
x:              DB      0
y:              DB      0
dx:             DB      1
dy:             DB      1
under:          DB      0
bounces:        DB      0
frame:          DW      0

stack_bottom:   DS      64
stack_top:      DB      0

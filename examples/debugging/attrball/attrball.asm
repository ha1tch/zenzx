; attrball.asm - a ball of three colours, drawn with attributes alone, bouncing around the screen
; on integer physics and changing shape as it goes: round in flight, small near the top of its
; arc, squashed flat when it hits the floor, squashed tall when it hits a wall. Everything that
; can be a table is a table: the four shapes are 7x7 masks of colour indices, the colours are a
; four-entry table, and the physics is a few adds and compares on bytes.
;
; Units: positions in eighths of a cell (px = 8 * column), velocities in eighths of a cell a
; frame. Gravity adds 1 to vy every frame; the floor throws the ball back up at VLAUNCH, so the
; bounce never loses energy and the ball goes on for ever; a wall reverses vx. The centre stays
; in columns 3..28 and rows 3..20, so a 7x7 shape never needs clipping.
;
;   px, py    u8   the centre, in eighths of a cell: column = px / 8, row = py / 8
;   vx, vy    u8   velocity, two's complement (vy > 127 means going up)
;   cx, cy    u8   the centre's cell, as last drawn
;   shape     u8   0 round, 1 small, 2 wide (floor), 3 tall (wall): the table in use
;   squash    u8   frames left of a squash, 0 when none
;   bounces   u8   floor and wall hits
;   frame     u16  frames drawn
;
;   zenas assemble attrball.asm attrball.bin --sld --sym
;   zenzx -bin=attrball.bin -binaddr=0x8000        (Alt+D: sym debug/attrball.sym; view py; view vy;
;                                                   view shape; stop shape == 2  -- the next floor hit)

ATTRS           EQU     0x5800
GRAV            EQU     1
VLAUNCH         EQU     12              ; eighths of a cell a frame, upwards, off the floor
FLOOR           EQU     20 * 8          ; the lowest the centre goes (row 20)
LEFT            EQU     3 * 8
RIGHT           EQU     28 * 8
SQUASH_FRAMES   EQU     5
SHAPE_ROUND     EQU     0
SHAPE_SMALL     EQU     1
SHAPE_WIDE      EQU     2
SHAPE_TALL      EQU     3

                ORG     0x8000

main:
                DI
                LD      SP, stack_top
                CALL    clear_screen
                LD      HL, 0
                LD      (frame), HL
                XOR     A
                LD      (bounces), A
                LD      (squash), A
                LD      (shape), A
                LD      A, 6 * 8
                LD      (px), A
                LD      A, 6 * 8
                LD      (py), A
                LD      A, 2
                LD      (vx), A
                LD      A, 0
                LD      (vy), A
                CALL    cell_of_centre  ; cx, cy for the first erase
loop:
                EI
                HALT
                CALL    erase_ball      ; the box where it was, back to the background
                CALL    physics         ; px, py, vx, vy, bounces, squash
                CALL    choose_shape    ; shape from squash and vy
                CALL    cell_of_centre  ; cx, cy
                CALL    draw_ball       ; the shape's table through the colour table
                LD      HL, (frame)
                INC     HL
                LD      (frame), HL
                JR      loop

; --- the background: every cell black -------------------------------------------
clear_screen:
                LD      HL, ATTRS
                LD      DE, ATTRS + 1
                LD      BC, 767
                LD      (HL), 0
                LDIR
                RET

; --- physics: gravity, the floor, the walls ----------------------------------------
physics:
                LD      A, (vy)
                ADD     A, GRAV         ; gravity
                LD      (vy), A
                LD      B, A
                LD      A, (py)
                ADD     A, B            ; py += vy (two's complement: 0xF4 is -12)
                CP      FLOOR + 1
                JR      C, ph_above     ; still above the floor
                LD      A, FLOOR        ; sit on the floor
                LD      B, A
                LD      A, 256 - VLAUNCH
                LD      (vy), A         ; and go up
                LD      A, B
                CALL    bounce
                LD      A, SQUASH_FRAMES
                LD      (squash), A
                LD      A, SHAPE_WIDE
                LD      (squash_shape), A
                LD      A, B
ph_above:
                LD      (py), A
                LD      A, (vx)
                LD      B, A
                LD      A, (px)
                ADD     A, B            ; px += vx
                CP      LEFT
                JR      C, ph_wall
                CP      RIGHT + 1
                JR      C, ph_inside
ph_wall:
                LD      A, (vx)
                NEG
                LD      (vx), A         ; turn round
                LD      A, (px)         ; stay where it was this frame
                CALL    bounce
                PUSH    AF
                LD      A, SQUASH_FRAMES
                LD      (squash), A
                LD      A, SHAPE_TALL
                LD      (squash_shape), A
                POP     AF
ph_inside:
                LD      (px), A
                RET

; bounce: one more hit; keeps A
bounce:
                PUSH    AF
                LD      A, (bounces)
                INC     A
                LD      (bounces), A
                POP     AF
                RET

; --- the shape: squashed while squash counts down, small near the apex, else round ---
choose_shape:
                LD      A, (squash)
                OR      A
                JR      Z, cs_free
                DEC     A
                LD      (squash), A
                LD      A, (squash_shape)
                LD      (shape), A
                RET
cs_free:
                LD      A, (vy)
                ADD     A, 3            ; -3..2 -> 0..5: slow, near the top of the arc
                CP      6
                LD      A, SHAPE_SMALL
                JR      C, cs_set
                LD      A, SHAPE_ROUND
cs_set:
                LD      (shape), A
                RET

; --- cx = px / 8, cy = py / 8 -------------------------------------------------------
cell_of_centre:
                LD      A, (px)
                RRCA
                RRCA
                RRCA
                AND     31
                LD      (cx), A
                LD      A, (py)
                RRCA
                RRCA
                RRCA
                AND     31
                LD      (cy), A
                RET

; --- HL = the attribute cell at (cx - 3, cy - 3), the box's top-left corner ---------
box_address:
                LD      A, (cy)
                SUB     3
                LD      L, A
                LD      H, 0
                ADD     HL, HL
                ADD     HL, HL
                ADD     HL, HL
                ADD     HL, HL
                ADD     HL, HL          ; row * 32
                LD      A, (cx)
                SUB     3
                LD      E, A
                LD      D, 0
                ADD     HL, DE
                LD      DE, ATTRS
                ADD     HL, DE
                RET

; --- erase: the 7x7 box at the last cx, cy back to black ----------------------------
erase_ball:
                CALL    box_address
                LD      C, 7            ; rows
er_row:
                LD      B, 7
er_col:
                LD      (HL), 0
                INC     HL
                DJNZ    er_col
                LD      DE, 32 - 7
                ADD     HL, DE          ; next row of the box
                DEC     C
                JR      NZ, er_row
                RET

; --- draw: the shape's 49 indices through the colour table, 0 left untouched -------
draw_ball:
                CALL    box_address     ; HL = the screen
                LD      A, (shape)
                LD      E, A
                LD      D, 0
                LD      IX, shapes
                ADD     IX, DE
                ADD     IX, DE          ; IX = shapes + 2 * shape: the table's address
                LD      E, (IX + 0)
                LD      D, (IX + 1)     ; DE = the 7x7 table
                LD      C, 7
dr_row:
                LD      B, 7
dr_col:
                LD      A, (DE)         ; the colour index
                INC     DE
                OR      A
                JR      Z, dr_skip      ; 0: outside the ball, the background stays
                PUSH    HL
                LD      HL, colours
                ADD     A, L
                LD      L, A            ; colours is in one page: no carry into H
                LD      A, (HL)
                POP     HL
                LD      (HL), A
dr_skip:
                INC     HL
                DJNZ    dr_col
                PUSH    DE
                LD      DE, 32 - 7
                ADD     HL, DE
                POP     DE
                DEC     C
                JR      NZ, dr_row
                RET

; --- tables ---------------------------------------------------------------------------
; colour index -> attribute: 0 unused (never drawn), 1 the rim, 2 the middle, 3 the core
colours:        DB      0x00, 0x48, 0x50, 0x70      ; black; bright blue, red, yellow PAPER

shapes:         DW      shape_round, shape_small, shape_wide, shape_tall

shape_round:    DB      0,0,1,1,1,0,0
                DB      0,1,2,2,2,1,0
                DB      1,2,3,3,3,2,1
                DB      1,2,3,3,3,2,1
                DB      1,2,3,3,3,2,1
                DB      0,1,2,2,2,1,0
                DB      0,0,1,1,1,0,0

shape_small:    DB      0,0,0,0,0,0,0
                DB      0,0,1,1,1,0,0
                DB      0,1,2,2,2,1,0
                DB      0,1,2,3,2,1,0
                DB      0,1,2,2,2,1,0
                DB      0,0,1,1,1,0,0
                DB      0,0,0,0,0,0,0

shape_wide:     DB      0,0,0,0,0,0,0           ; flat on the floor: 7 wide, 4 tall, sitting low
                DB      0,0,0,0,0,0,0
                DB      0,0,0,0,0,0,0
                DB      0,1,2,2,2,1,0
                DB      1,2,3,3,3,2,1
                DB      1,2,3,3,3,2,1
                DB      0,1,2,2,2,1,0

shape_tall:     DB      0,0,1,1,1,0,0           ; against a wall: 3 wide, 7 tall
                DB      0,0,1,2,1,0,0
                DB      0,0,2,3,2,0,0
                DB      0,0,2,3,2,0,0
                DB      0,0,2,3,2,0,0
                DB      0,0,1,2,1,0,0
                DB      0,0,1,1,1,0,0

; --- variables ----------------------------------------------------------------------
px:             DB      0
py:             DB      0
vx:             DB      0
vy:             DB      0
cx:             DB      0
cy:             DB      0
shape:          DB      0
squash:         DB      0
squash_shape:   DB      0
bounces:        DB      0
frame:          DW      0

stack_bottom:   DS      64
stack_top:      DB      0

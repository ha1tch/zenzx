; curvebank.asm - a 128K program that keeps its animation in RAM banks: 40 frames of a moving
; curve, each rendered into an offscreen buffer the size of one screen third (2048 bytes, the
; bitmap only) and copied to its place in banks 1, 3, 4, 6 and 7 -- eight thirds to a bank, so
; each bank is exactly full (8 * 2048 = 16384). Then it plays the frames back, one third of the
; screen, 20 a second: 40 frames are two seconds of loop.
;
; Everything that is arithmetic was done beforehand, in Python (gen_curves.py): curves.bin is
; the y of the curve for every x of every frame, crctab.bin the CRC table. The Z80 only
; renders: clear the buffer, draw the top and bottom rows, plot each point and its mirror
; (63 - y), copy the buffer into the frame's bank, and make the bank's copy's CRC-16 as a check.
;
; Where things are, so that a debugger can look:
;
;   frame k (0..39)   bank bank_list[k / 8], offset (k mod 8) * 0x0800, at 0xC000 + offset when
;                     its bank is paged in; 3:0800 is frame 9, 7:3800 is frame 39
;   BUF  0x6000       the offscreen third, in the bank 5 RAM at 0x4000..0x7FFF
;   curves  0x8800    40 * 256 bytes, the curve of frame k at curves + k * 256
;   crctab  0xB000    the high bytes of the CRC table, then (0xB100) the low bytes
;   frame_sum         40 words, the CRC-16 of each frame as read back from its bank
;
;   built    u8   frames rendered and stored so far, 0..40; the frame being built is `built`
;   shown    u8   the frame on the screen (the middle third)
;   tick     u8   interrupts since the last step
;   step     u8   steps taken; bit 0 picks pace[0] = 2 or pace[1] = 3 interrupts, 2.5 on average
;   bankm    u8   what the program last wrote to port 0x7FFD: bits 0-2 the bank at 0xC000,
;                 0x10 ROM 1; between frames it is 0x10, bank 0 at 0xC000
;
; The top third holds the program's name (the ROM's character set, copied in), the bottom the
; map of the banks: a row a bank, a cell a third; blue is not built yet, the colour of the bank
; when it is, white the frame on the screen.
;
;   python3 gen_curves.py                                   (curves.bin, crctab.bin)
;   zenas assemble curvebank.asm curvebank.bin --sld --sym
;   zenzx -model=128k -dzrp on                              (DeZog: F5; break in store_frame)

ATTRS           EQU     0x5800
SCREEN3         EQU     0x4800          ; the middle third of the bitmap
BUF             EQU     0x6000          ; the offscreen third, 256-aligned
BUF_HI          EQU     0x60
THIRD           EQU     2048
FRAMES          EQU     40
ROM1            EQU     0x10            ; port 0x7FFD bit 4: the 48K BASIC ROM at 0x0000
CURVES          EQU     0x8800
CURVES_HI       EQU     0x88
CRC_HI_TAB      EQU     0xB0            ; high byte of the address of the table's high bytes
CRC_LO_TAB      EQU     0xB1

                ORG     0x8000

main:
                DI
                LD      SP, stack_top
                IM      1
                LD      IY, 0x5C3A      ; the ROM's interrupt routine expects it
                LD      A, ROM1         ; bank 0 at 0xC000, ROM 1: the character set is at 0x3D00
                CALL    select
                CALL    clear_screen
                LD      HL, name
                LD      DE, 0x4000      ; row 0, column 0
                LD      BC, ATTRS
                CALL    print_text
                CALL    print_labels
                XOR     A
                LD      (built), A
                LD      (shown), A
                LD      (tick), A
                LD      (step), A
build:
                CALL    draw_map
                LD      A, (built)
                CP      FRAMES
                JR      Z, built_all
                CALL    render_frame    ; frame `built` into BUF
                CALL    store_frame     ; BUF into its bank, and the bank's CRC into frame_sum
                LD      HL, built
                INC     (HL)
                JR      build
built_all:
                CALL    show_frame      ; frame 0 on the screen
animate:
                CALL    draw_map
wait:
                EI
                HALT
                LD      HL, tick
                INC     (HL)
                LD      A, (step)
                AND     1
                LD      E, A
                LD      D, 0
                LD      HL, pace
                ADD     HL, DE
                LD      A, (tick)
                CP      (HL)            ; the interrupts this step takes: 2, then 3
                JR      C, wait
                XOR     A
                LD      (tick), A
                LD      HL, step
                INC     (HL)
                LD      A, (shown)
                INC     A
                CP      FRAMES
                JR      C, next_frame
                XOR     A
next_frame:
                LD      (shown), A
                CALL    show_frame
                JR      animate

; --- the screen: black, the middle third green and bright ---------------------------
clear_screen:
                LD      HL, 0x4000
                LD      DE, 0x4001
                LD      BC, 0x17FF
                LD      (HL), 0
                LDIR
                LD      HL, ATTRS
                LD      DE, ATTRS + 1
                LD      BC, 767
                LD      (HL), 0x07
                LDIR
                LD      HL, ATTRS + 8 * 32
                LD      DE, ATTRS + 8 * 32 + 1
                LD      BC, 255
                LD      (HL), 0x44      ; BRIGHT, PAPER 0, INK 4
                LDIR
                RET

; --- port 0x7FFD: A = the value; bankm remembers it ----------------------------------
select:
                LD      (bankm), A
                LD      BC, 0x7FFD
                OUT     (C), A
                RET

; --- where a frame lives: A = frame; returns A = port value for its bank, DE = the address
; of its third in that bank (0xC000 + (frame mod 8) * 0x800) ---------------------------
locate:
                LD      C, A
                RRCA
                RRCA
                RRCA
                AND     0x1F            ; frame / 8: which of the five banks
                LD      E, A
                LD      D, 0
                LD      HL, bank_list
                ADD     HL, DE
                LD      B, (HL)         ; the bank
                LD      A, C
                AND     7               ; which third of that bank
                ADD     A, A
                ADD     A, A
                ADD     A, A            ; times 8: a third is 8 * 256 bytes
                ADD     A, 0xC0         ; the bank is paged in at 0xC000
                LD      D, A
                LD      E, 0
                LD      A, B
                OR      ROM1
                RET

; --- render frame `built` into BUF -----------------------------------------------------
render_frame:
                LD      HL, BUF
                LD      DE, BUF + 1
                LD      BC, THIRD - 1
                LD      (HL), 0
                LDIR                    ; blank
                LD      HL, BUF
                LD      DE, BUF + 1
                LD      BC, 31
                LD      (HL), 0xFF
                LDIR                    ; y = 0, the top row
                LD      HL, BUF + 0x7E0
                LD      DE, BUF + 0x7E1
                LD      BC, 31
                LD      (HL), 0xFF
                LDIR                    ; y = 63, the bottom row
                LD      A, (built)
                ADD     A, CURVES_HI    ; curves + frame * 256
                LD      H, A
                LD      L, 0
                PUSH    HL
                POP     IX
                LD      C, 0            ; x
rf_x:
                LD      A, (IX+0)       ; y for this x, from the table
                CALL    plot
                LD      A, 63
                SUB     (IX+0)          ; and the mirror of it
                CALL    plot
                INC     IX
                INC     C
                JR      NZ, rf_x        ; 256 columns
                RET

; --- plot: A = y (0..63), C = x (kept): set the pixel in BUF. The byte is at
; (y & 7) * 256 + (y >> 3) * 32 + x / 8, the bit 0x80 >> (x & 7) from bitmask ------------
plot:
                LD      B, A
                AND     7
                ADD     A, BUF_HI
                LD      H, A            ; BUF + (y & 7) * 256
                LD      A, B
                AND     0x38            ; (y >> 3) << 3
                ADD     A, A
                ADD     A, A            ; (y >> 3) << 5
                LD      L, A
                LD      A, C
                RRCA
                RRCA
                RRCA
                AND     0x1F            ; x / 8
                OR      L
                LD      L, A
                LD      A, C
                AND     7
                LD      E, A
                LD      D, 0
                PUSH    HL
                LD      HL, bitmask
                ADD     HL, DE
                LD      A, (HL)
                POP     HL
                OR      (HL)
                LD      (HL), A
                RET

; --- store frame `built`: BUF into its bank, then the CRC-16 of what the bank holds -------
store_frame:
                LD      A, (built)
                CALL    locate          ; A = port value, DE = where
                CALL    select          ; its bank at 0xC000
                LD      HL, BUF
                LD      BC, THIRD
                LDIR                    ; DE is now the end of the third
                LD      A, D
                LD      (sum_end), A    ; its end, high byte
                SUB     8
                LD      D, A            ; DE = its start again (E is 0)
                LD      HL, 0xFFFF      ; the CRC
crc_byte:
                LD      A, (DE)
                XOR     H
                LD      C, A            ; the index
                LD      B, CRC_HI_TAB
                LD      A, (BC)
                XOR     L
                LD      H, A            ; high byte: low byte ^ table high
                LD      B, CRC_LO_TAB
                LD      A, (BC)
                LD      L, A            ; low byte: table low
                INC     DE
                LD      A, (sum_end)
                CP      D
                JR      NZ, crc_byte
                PUSH    HL
                LD      A, ROM1
                CALL    select          ; the home bank, bank 0, at 0xC000 again
                LD      A, (built)
                ADD     A, A
                LD      E, A
                LD      D, 0
                LD      HL, frame_sum
                ADD     HL, DE
                POP     DE
                LD      (HL), E
                INC     HL
                LD      (HL), D
                RET

; --- show frame `shown`: its third from its bank onto the middle third of the screen -----
show_frame:
                DI
                LD      A, (shown)
                CALL    locate
                CALL    select
                EX      DE, HL
                LD      DE, SCREEN3
                LD      BC, THIRD
                LDIR
                LD      A, ROM1
                JP      select          ; the home bank again, and back to the caller

; --- print_text: HL = text, 0-ended; DE = bitmap address, BC = attribute address.
; Characters are copied from the ROM's set; HL is left after the 0 ------------------------
print_text:
                LD      A, (HL)
                INC     HL
                OR      A
                RET     Z
                PUSH    HL
                PUSH    BC
                SUB     32
                LD      L, A
                LD      H, 0
                ADD     HL, HL
                ADD     HL, HL
                ADD     HL, HL          ; 8 bytes a character
                LD      BC, 0x3D00
                ADD     HL, BC
                PUSH    DE
                LD      B, 8
pt_row:
                LD      A, (HL)
                LD      (DE), A
                INC     HL
                INC     D               ; the next pixel line of the row
                DJNZ    pt_row
                POP     DE
                INC     E               ; the next column
                POP     BC
                LD      A, 0x38         ; INK 0, PAPER 7
                LD      (BC), A
                INC     BC
                POP     HL
                JR      print_text

; --- the five bank labels, rows 17 to 21 ---------------------------------------------------
print_labels:
                LD      HL, labels
                LD      DE, 0x5020      ; row 17 of the bottom third
                LD      BC, ATTRS + 17 * 32
                LD      A, 5
pl_row:
                PUSH    AF
                PUSH    DE
                PUSH    BC
                CALL    print_text
                POP     BC
                POP     DE
                LD      A, E
                ADD     A, 32
                LD      E, A            ; the next row's bitmap
                PUSH    HL
                LD      HL, 32
                ADD     HL, BC
                LD      B, H
                LD      C, L            ; and attributes
                POP     HL
                POP     AF
                DEC     A
                JR      NZ, pl_row
                RET

; --- the map: a row a bank, a cell (two columns) a third ---------------------------------
draw_map:
                LD      HL, ATTRS + 17 * 32 + 7
                LD      DE, bank_attr
                LD      C, 0            ; the frame this cell stands for
dm_row:
                LD      B, 8
dm_cell:
                LD      A, (built)
                CP      C
                JR      C, dm_empty     ; built < frame
                JR      Z, dm_empty     ; built == frame: not stored yet
                LD      A, (shown)
                CP      C
                LD      A, (DE)         ; the bank's colour (a load keeps the flags)
                JR      NZ, dm_put
                LD      A, 0x78         ; the frame on the screen: BRIGHT white
                JR      dm_put
dm_empty:
                LD      A, 0x08         ; PAPER blue
dm_put:
                LD      (HL), A
                INC     HL
                LD      (HL), A
                INC     HL
                INC     HL              ; a gap between cells
                INC     C
                DJNZ    dm_cell
                INC     DE              ; the next bank
                PUSH    BC
                LD      BC, 8           ; 24 columns done, 32 a row
                ADD     HL, BC
                POP     BC
                LD      A, C
                CP      FRAMES
                JR      NZ, dm_row
                RET

; --- data --------------------------------------------------------------------------------
name:           DB      "curvebank.asm", 0
labels:         DB      "bank 1", 0, "bank 3", 0, "bank 4", 0, "bank 6", 0, "bank 7", 0
bank_list:      DB      1, 3, 4, 6, 7   ; the banks a running 128K leaves free (0, 2, 5 are in use)
bank_attr:      DB      0x10, 0x18, 0x20, 0x28, 0x30    ; red, magenta, green, cyan, yellow
pace:           DB      2, 3            ; interrupts a step: 2.5 on average, 20 frames a second
bitmask:        DB      0x80, 0x40, 0x20, 0x10, 0x08, 0x04, 0x02, 0x01

built:          DB      0
shown:          DB      0
tick:           DB      0
step:           DB      0
sum_end:        DB      0
bankm:          DB      0

frame_sum:      DS      FRAMES * 2

stack_bottom:   DS      64
stack_top:

code_end:
                DS      CURVES - code_end       ; up to the tables

curves:         INCBIN  "curves.bin"            ; 40 * 256, to 0xB000
crctab:         INCBIN  "crctab.bin"            ; 0xB000 high bytes, 0xB100 low bytes

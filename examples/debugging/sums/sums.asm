; sums.asm - a few calculations whose results are easy to recognise from a debugger or a script:
; every answer is a well-known number, so a watch on it says at once whether the program ran.
;
;   total     u16  the sum 1+2+...+100            = 5050   (0x13BA)
;   product   u16  123 x 45, by shift-and-add     = 5535   (0x159F)
;   fib       u8   fib[0..12] = 1 1 2 3 5 8 13 21 34 55 89 144 233  (13 bytes)
;   squares   u8   n*n for n = 1..15, as bytes    = 1 4 9 16 25 ... 225 (15 bytes)
;   checksum  u8   the bytes of fib added up, mod 256   = 97 (0x61): 609 mod 256
;   passes    u16  how many times the whole set has been computed; it counts up for ever
;
; The results are computed again every frame (EI; HALT), so `passes` keeps changing while the
; totals stay the same: a watch on `total` settles at 5050 and one on `passes` ticks at 50 Hz.
;
;   zenas assemble sums.asm sums.bin --sld --sym
;   zenzx-headless -bin=sums.bin -binaddr=0x8000 -script=sums-check.zen    (or the window's debugger:
;   view total u16; view passes u16; stop passes == 100)
;
; In a .zen script:   sym sums.sym  /  wait-mem total u16 == 5050  /  dump-mem product 16 product

                ORG     0x8000

main:
                DI
                LD      SP, stack_top
                CALL    print_name      ; which program this is, on the top line
                LD      HL, 0
                LD      (passes), HL
again:
                CALL    sum_1_to_100
                CALL    multiply
                CALL    fibonacci
                CALL    square_table
                CALL    sum_fib
                LD      HL, (passes)
                INC     HL
                LD      (passes), HL
                EI
                HALT                    ; once a frame
                JR      again

; --- total = 1 + 2 + ... + 100 --------------------------------------------
sum_1_to_100:
                LD      HL, 0           ; running total
                LD      DE, 1           ; the next number
                LD      B, 100
s_loop:
                ADD     HL, DE
                INC     DE
                DJNZ    s_loop
                LD      (total), HL
                RET

; --- product = 123 x 45, shift-and-add on 16 bits --------------------------
multiply:
                LD      HL, 0
                LD      DE, 123
                LD      A, 45
m_loop:
                SRL     A               ; lowest bit of the multiplier into carry
                JR      NC, m_skip
                ADD     HL, DE
m_skip:
                EX      DE, HL
                ADD     HL, HL          ; DE = DE * 2
                EX      DE, HL
                OR      A
                JR      NZ, m_loop
                LD      (product), HL
                RET

; --- fib[0..12] ------------------------------------------------------------
fibonacci:
                LD      HL, fib
                LD      B, 1            ; fib[n-2]
                LD      C, 1            ; fib[n-1]
                LD      (HL), B
                INC     HL
                LD      (HL), C
                INC     HL
                LD      D, 11           ; eleven more
f_loop:
                LD      A, B
                ADD     A, C
                LD      (HL), A
                INC     HL
                LD      B, C
                LD      C, A
                DEC     D
                JR      NZ, f_loop
                RET

; --- squares[n-1] = n*n for n = 1..15, by adding odd numbers ----------------
square_table:
                LD      HL, squares
                LD      A, 0            ; the square so far
                LD      C, 1            ; the next odd number
                LD      B, 15
q_loop:
                ADD     A, C            ; n*n = (n-1)*(n-1) + (2n-1)
                LD      (HL), A
                INC     HL
                INC     C
                INC     C
                DJNZ    q_loop
                RET

; --- checksum = the 13 bytes of fib added up, mod 256 ----------------------
sum_fib:
                LD      HL, fib
                LD      B, 13
                XOR     A
c_loop:
                ADD     A, (HL)
                INC     HL
                DJNZ    c_loop
                LD      (checksum), A
                RET

; --- data -----------------------------------------------------------------
total:          DW      0
product:        DW      0
checksum:       DB      0
passes:         DW      0
fib:            DS      13
squares:        DS      15

; --- the program's name on the top line, so a screen that shows nothing else says which
; program this is: the 48K ROM's character set (8 bytes a character at 0x3D00) copied into the
; first character row, black on white
print_name:
                LD      HL, name
                LD      DE, 0x4000      ; row 0, column 0 of the pixel area
                LD      BC, 0x5800      ; its attribute row
pn_char:
                LD      A, (HL)
                OR      A
                RET     Z
                INC     HL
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
pn_row:
                LD      A, (HL)
                LD      (DE), A
                INC     HL
                INC     D               ; the next pixel line of the row
                DJNZ    pn_row
                POP     DE
                INC     E               ; the next column
                POP     BC
                LD      A, 0x38         ; INK 0, PAPER 7
                LD      (BC), A
                INC     BC
                POP     HL
                JR      pn_char

name:           DB      "sums.asm", 0

stack_bottom:   DS      64
stack_top:      DB      0

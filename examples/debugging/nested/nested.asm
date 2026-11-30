; nested.asm - a small Z80 program with several levels of nested CALLs, PUSH/POP
; register saving, and a program-managed stack distinct from the entry SP. Assembled
; with zenas; loaded at 0x8000 and debugged over DZRP from DeZog.
;
; Shape:
;   main sets its own stack (MYSTACK), then CALLs compute
;   compute CALLs level1 -> level2 -> level3 (3 deep), each saving regs on the stack
;   level3 adds 7 to a running sum in RESULT, then returns up
;   back in main, a JR spin keeps an attached debugger's PC in range

                ORG     0x8000

; --- entry -----------------------------------------------------------------
main:
                DI
                LD      SP, MYSTACK     ; program's own stack, away from the ROM/system SP
                CALL    print_name      ; which program this is, on the top line
                LD      A, 0
                LD      (RESULT), A
                CALL    compute         ; depth 1
spin:
                JR      spin            ; stay put so an attached debugger has a stable PC

; --- compute: saves BC/DE/HL, loops the nested chain, restores ------------
compute:
                PUSH    BC
                PUSH    DE
                PUSH    HL
                LD      B, 3            ; three iterations of the nested chain
compute_loop:
                CALL    level1          ; depth 2 -> 3 -> 4
                DJNZ    compute_loop
                POP     HL
                POP     DE
                POP     BC
                RET

; --- level1: trivial frame, calls level2 ----------------------------------
level1:
                PUSH    AF
                CALL    level2          ; depth 3 -> 4
                POP     AF
                RET

; --- level2: sets HL to the accumulator cell, calls level3 ----------------
level2:
                PUSH    HL
                LD      HL, RESULT
                CALL    level3          ; depth 4
                POP     HL
                RET

; --- level3: add 7 to (RESULT), the innermost frame -----------------------
level3:
                LD      A, (RESULT)
                ADD     A, 7
                LD      (RESULT), A
                RET

; --- data -----------------------------------------------------------------
RESULT:         DB      0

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

name:           DB      "nested.asm", 0

; --- program stack: 64 bytes of headroom; SP is loaded at the top (MYSTACK)
STACKBOT:       DS      64
MYSTACK:        DB      0               ; SP starts here and grows down into STACKBOT

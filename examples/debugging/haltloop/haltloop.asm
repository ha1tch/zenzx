; haltloop.asm - the smallest program that needs the frame interrupt to make progress.
; It is the program of ZenZX's tests TestAdapterContinueDeliversInterrupts (DeZog's CONTINUE
; runs the machine's own frames) and the wait-stop script tests (scriptdebug_test.go), where it
; was given as bytes: 31 00 81 FB 76 C3 03 80 at 0x8000 (the same loop here, after its name is
; printed, with the stack at a label so that DeZog's topOfStack can name it). A breakpoint at
; `after` is only reached when the 50 Hz interrupt wakes the HALT and the 48K ROM's IM 1 handler
; returns.
;
;   zenas assemble haltloop.asm haltloop.bin --sld --sym
;   zenzx -dzrp on -dzrp-config-dir .        then F5 in VS Code, breakpoint on `after`
;
; Needs a stack (the handler pushes the return address) and IM 1 (the ROM's handler at 0x38).

                ORG     0x8000

main:
                LD      SP, stack_top   ; a stack of our own, above the code
                CALL    print_name      ; which program this is, on the top line
loop:
                EI
                HALT                    ; sleep until the frame interrupt
after:
                JP      loop            ; here only after an interrupt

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

name:           DB      "haltloop.asm", 0

stack_bottom:   DS      32
stack_top:      DB      0

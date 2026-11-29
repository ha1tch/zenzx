//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"regexp"
	"strings"

	"github.com/ha1tch/zenui"
)

// The debugger's colours: a little highlighting of the assembler and the machine code in the
// transcript, in the Catppuccin palette (https://catppuccin.com). It is kept small on purpose.
// Only the lines of a disassembly and of a memory dump are coloured, in five colours: the address
// is dimmed, the bytes are in one colour, and in the instruction the mnemonic, the registers (and
// condition codes) and the numbers have one each. Everything else, the punctuation and every
// other line of the transcript, stays in the HUD's own text colour.
//
// Which flavour of the palette, or none, is the Colours row of Preferences > Debugger
// (settings.json: debuggerColours). The three flavours offered are the dark ones, since the HUD's
// panel is dark whatever the program's theme is; Latte is made for a light ground and is not
// among them.

// hudColours is the choice of Preferences > Debugger > Colours.
type hudColours int

const (
	hudColoursOff hudColours = iota
	hudColoursMocha
	hudColoursMacchiato
	hudColoursFrappe
)

// hudColoursWords are the choices as settings.json spells them, in the order of the constants,
// and hudColoursNames as the Preferences window shows them.
var (
	hudColoursWords = [...]string{"off", "mocha", "macchiato", "frappe"}
	hudColoursNames = []string{"Off", "Mocha", "Macchiato", "Frappe"}
)

func (c hudColours) String() string {
	if c < 0 || int(c) >= len(hudColoursWords) {
		return hudColoursWords[hudColoursMocha]
	}
	return hudColoursWords[c]
}

// parseHudColours reads a settings word, returning def for one it does not know.
func parseHudColours(w string, def hudColours) hudColours {
	for i, x := range hudColoursWords {
		if x == w {
			return hudColours(i)
		}
	}
	return def
}

// hudInk is what a piece of a transcript line is, which decides its colour.
type hudInk int

const (
	inkText     hudInk = iota // the HUD's own text colour
	inkAddress                // the address a line begins with
	inkBytes                  // machine code: an instruction's bytes, a dump's bytes
	inkMnemonic               // LD, JP, ...
	inkRegister               // registers and condition codes
	inkNumber                 // immediates, addresses and displacements
	hudInkCount
)

// hudPalette is the colour of each ink.
type hudPalette [hudInkCount]zenui.Colour

// The flavours, with the palette's own names for the colours: Overlay 1, Teal, Mauve, Blue, Peach.
var hudFlavours = map[hudColours][hudInkCount]uint32{
	hudColoursMocha:     {inkAddress: 0x7f849c, inkBytes: 0x94e2d5, inkMnemonic: 0xcba6f7, inkRegister: 0x89b4fa, inkNumber: 0xfab387},
	hudColoursMacchiato: {inkAddress: 0x8087a2, inkBytes: 0x8bd5ca, inkMnemonic: 0xc6a0f6, inkRegister: 0x8aadf4, inkNumber: 0xf5a97f},
	hudColoursFrappe:    {inkAddress: 0x838ba7, inkBytes: 0x81c8be, inkMnemonic: 0xca9ee6, inkRegister: 0x8caaee, inkNumber: 0xef9f76},
}

// palette is the colours of the choice c, over the text colour text. ok is false when the
// highlighting is off (or c is no choice), and the transcript is then drawn in text alone.
func (c hudColours) palette(text zenui.Colour) (p hudPalette, ok bool) {
	flavour, found := hudFlavours[c]
	if !found {
		return p, false
	}
	for ink := range p {
		rgb := flavour[ink]
		p[ink] = zenui.Colour{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 0xff}
	}
	p[inkText] = text
	return p, true
}

// hudSpan is a run of a line in one ink.
type hudSpan struct {
	text string
	ink  hudInk
}

var (
	// A line of a disassembly as debugcmd.RenderDisasm writes it: a space, the address, two
	// spaces, one to four bytes padded to a column, and the instruction.
	hudDisasmLine = regexp.MustCompile(`^( )([0-9A-F]{4})(  )([0-9A-F]{2}(?: [0-9A-F]{2}){0,3})( {2,})([A-Za-z.?][^ ]*)(.*)$`)
	// A line of a memory dump as debugcmd.RenderMem writes it: a space, the address, two spaces,
	// eight places of "XX " (blank past the end of the dump), a space and eight characters.
	hudMemLine = regexp.MustCompile(`^( )([0-9A-F]{4})(  )((?:[0-9A-F]{2} ){1,8})((?:   ){0,7} .{8})$`)
	// The pieces of an instruction's operands that have a colour: a number, or a word (a register
	// or condition code when it is one of hudRegisters, else a name, which has none).
	hudOperandToken = regexp.MustCompile(`0[xX][0-9A-Fa-f]+|\$[0-9A-Fa-f]+|[0-9][0-9A-Fa-f]*[Hh]?|[A-Za-z_][A-Za-z0-9_]*'?`)
)

// hudRegisters are the words of an operand that are registers or condition codes.
var hudRegisters = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields("A B C D E H L I R AF AF' BC DE HL SP PC IX IY IXH IXL IYH IYL NZ Z NC PO PE P M") {
		m[w] = true
	}
	return m
}()

// hudSpans cuts a line of the transcript into the runs that are drawn in one ink each. A line
// that is neither of a disassembly nor of a memory dump is one run of text. The runs joined are
// the line, to the character.
func hudSpans(line string) []hudSpan {
	if m := hudMemLine.FindStringSubmatch(line); m != nil && len(m[4])+len(m[5]) == 3*8+1+8 {
		return joinSpans([]hudSpan{{m[1], inkText}, {m[2], inkAddress}, {m[3], inkText}, {m[4], inkBytes}, {m[5], inkText}})
	}
	if m := hudDisasmLine.FindStringSubmatch(line); m != nil {
		spans := []hudSpan{{m[1], inkText}, {m[2], inkAddress}, {m[3], inkText}, {m[4], inkBytes}, {m[5], inkText}, {m[6], inkMnemonic}}
		return joinSpans(append(spans, operandSpans(m[7])...))
	}
	return []hudSpan{{line, inkText}}
}

// operandSpans cuts an instruction's operands: numbers, registers and condition codes in their
// inks, and the rest (brackets, commas, signs, names) in text.
func operandSpans(s string) []hudSpan {
	var out []hudSpan
	at := 0
	for _, loc := range hudOperandToken.FindAllStringIndex(s, -1) {
		if loc[0] > at {
			out = append(out, hudSpan{s[at:loc[0]], inkText})
		}
		tok := s[loc[0]:loc[1]]
		ink := inkText
		switch c := tok[0]; {
		case c >= '0' && c <= '9', c == '$':
			ink = inkNumber
		case hudRegisters[strings.ToUpper(tok)]:
			ink = inkRegister
		}
		out = append(out, hudSpan{tok, ink})
		at = loc[1]
	}
	if at < len(s) {
		out = append(out, hudSpan{s[at:], inkText})
	}
	return out
}

// joinSpans drops the empty runs and joins neighbours of one ink.
func joinSpans(in []hudSpan) []hudSpan {
	out := in[:0]
	for _, s := range in {
		if s.text == "" {
			continue
		}
		if n := len(out); n > 0 && out[n-1].ink == s.ink {
			out[n-1].text += s.text
			continue
		}
		out = append(out, s)
	}
	return out
}

// drawLine draws one line of the transcript at (x,y): in the palette's inks when the highlighting
// is on, and in the text colour alone when it is off.
func (h *debugHUD) drawLine(line string, x, y, scale int, text zenui.Colour) {
	palette, ok := h.colours.palette(text)
	if !ok {
		h.renderer.DrawText(line, x, y, scale, text)
		return
	}
	for _, s := range hudSpans(line) {
		h.renderer.DrawText(s.text, x, y, scale, palette[s.ink])
		x += h.renderer.TextWidth(s.text, scale)
	}
}

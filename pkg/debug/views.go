// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debug

import (
	"fmt"
	"strconv"
	"strings"
)

// Views: the variables a person wants to keep an eye on. A view is a name, an address and what
// the bytes there are to be read as; views are kept in named groups, in the order they were
// made. They are not watchpoints (breakpoint.go), which stop a run when a byte changes: a view
// stops nothing, it only says how to show a piece of memory. The engine keeps them for its
// machine, a surface shows them (the debugger's Watches window, the view command), and the
// reading of the memory is here so that every surface writes a value the same way.

// ViewKind is what the bytes of a view are.
type ViewKind int

const (
	ViewByte    ViewKind = iota // a number of 8 bits
	ViewWord                    // a number of 16 bits, low byte first
	ViewLong                    // a number of 32 bits, low byte first
	ViewStringZ                 // text that ends at a zero byte (ASCIIZ, a C string)
	ViewStringP                 // text with its length in its first byte (a Pascal string)
	ViewChars                   // text of a fixed number of characters (a C array of char)
)

// ViewBase is how a number is written. Text has no base.
type ViewBase int

const (
	BaseDec ViewBase = iota // 65535
	BaseHex                 // $FFFF
	BaseBin                 // %11111111 11111111
	BaseBCD                 // two decimal digits a byte, most significant byte first
)

// Limits of a view's text.
const (
	MaxViewText     = 64 // the most characters a view of text reads
	DefaultViewLen  = 8  // the length of a new fixed array of characters
	DefaultViewName = "Variables"
)

// View is one variable.
type View struct {
	Name string
	Addr uint16
	// Paged says Addr is an offset in Page, a RAM page the machine has (pages.go), rather than
	// in the memory as the CPU sees it.
	Paged bool
	Page  int
	Kind  ViewKind
	Base  ViewBase
	Len   int // of a fixed array of characters, 1 to MaxViewText

	// Symbol is the name the view was made from, or empty for a bare address. When the symbol
	// table changes, a view with a Symbol follows it to the new address (core.go); one made
	// from a bare address stays put. This is what makes saving a view sound (T-114).
	Symbol string

	// Stop is the condition that stops a run when it comes true (stops.go); none, to begin
	// with. It keeps its own last-test state. Hit says this view's condition is what stopped
	// the last run.
	Stop Condition
	Hit  bool
}

// ViewGroup is a named group of views. Collapsed is the state of its heading in a window: the
// engine keeps it so that it lasts as long as the group does.
type ViewGroup struct {
	Name      string
	Collapsed bool
	Views     []View
}

// IsText says whether the view is of text, which has no base.
func (v View) IsText() bool { return v.Kind >= ViewStringZ }

// Size is how many bytes a number takes; 0 for text.
func (v View) Size() int {
	switch v.Kind {
	case ViewByte:
		return 1
	case ViewWord:
		return 2
	case ViewLong:
		return 4
	}
	return 0
}

// Extent is how many bytes from Addr the view needs to be whole: a number's size, a fixed array's
// characters, and one byte for text that ends where its own terminator or length says.
func (v View) Extent() int {
	switch v.Kind {
	case ViewByte, ViewWord, ViewLong:
		return v.Size()
	case ViewStringZ, ViewStringP:
		return 1
	}
	return v.chars()
}

// KindWord and BaseWord are a view's type as the view command spells it.
func (v View) KindWord() string {
	switch v.Kind {
	case ViewByte:
		return "u8"
	case ViewWord:
		return "u16"
	case ViewLong:
		return "u32"
	case ViewStringZ:
		return "asciiz"
	case ViewStringP:
		return "pascal"
	}
	return "char " + strconv.Itoa(v.chars())
}

func (v View) BaseWord() string {
	if v.IsText() {
		return ""
	}
	return [...]string{"dec", "hex", "bin", "bcd"}[v.Base&3]
}

// TypeString is the whole type: "u16 hex", "asciiz", "char 8".
func (v View) TypeString() string {
	return strings.TrimSpace(v.KindWord() + " " + v.BaseWord())
}

func (v View) chars() int {
	if v.Len < 1 {
		return DefaultViewLen
	}
	return min(v.Len, MaxViewText)
}

// ParseViewType reads the words of a type into v, leaving what they do not mention as it was:
// a width (u8, u16, u32, or byte, word, long), a base (dec, hex, bin, bcd), or a kind of text
// (asciiz or cstr; pascal or pstr; char N or chars N, N characters). It returns the words it
// did not use, which begin at the first word that is not part of a type.
func ParseViewType(words []string, v *View) (rest []string, err error) {
	for len(words) > 0 {
		switch strings.ToLower(words[0]) {
		case "u8", "byte":
			v.Kind = ViewByte
		case "u16", "word":
			v.Kind = ViewWord
		case "u32", "long":
			v.Kind = ViewLong
		case "dec", "decimal":
			v.Base = BaseDec
		case "hex", "hexa":
			v.Base = BaseHex
		case "bin", "binary":
			v.Base = BaseBin
		case "bcd":
			v.Base = BaseBCD
		case "asciiz", "cstr":
			v.Kind = ViewStringZ
		case "pascal", "pstr":
			v.Kind = ViewStringP
		case "char", "chars":
			v.Kind = ViewChars
			if v.Len < 1 {
				v.Len = DefaultViewLen
			}
			if len(words) > 1 {
				if n, convErr := strconv.Atoi(words[1]); convErr == nil {
					if n < 1 || n > MaxViewText {
						return nil, fmt.Errorf("char %d: want 1 to %d characters", n, MaxViewText)
					}
					v.Len = n
					words = words[1:]
				}
			}
		default:
			return words, nil
		}
		words = words[1:]
	}
	return nil, nil
}

// ViewReader is the read function a view reads through: the CPU's view, or its page.
func (e *Engine) ViewReader(v View) func(addr uint16, n int) []byte { return e.Reader(v.page()) }

// FormatView reads the view's bytes from the machine and writes them as its type says.
func (e *Engine) FormatView(v View) string {
	e.SyncSymbols() // a surface that formats a view sees its symbol's current address
	if _, cur := e.FindView(v.Name); cur != nil {
		v = *cur // SyncSymbols may have moved the stored view; format where it is now
	}
	return v.Format(e.Reader(v.page()))
}

// page is the page a view reads, or NoPage.
func (v View) page() int {
	if v.Paged {
		return v.Page
	}
	return NoPage
}

// Where writes the view's address with its page, when it has one.
func (v View) Where() string { return FormatPagedAddr(v.page(), v.Addr) }

// Format writes the view's value, reading the memory through read (n bytes from an address,
// the address space wrapping).
func (v View) Format(read func(addr uint16, n int) []byte) string {
	switch v.Kind {
	case ViewStringZ:
		b := read(v.Addr, MaxViewText)
		for i, c := range b {
			if c == 0 {
				return quoteText(b[:i])
			}
		}
		return quoteText(b) + "..." // no end within what is read
	case ViewStringP:
		n := int(read(v.Addr, 1)[0])
		if n > MaxViewText {
			return quoteText(read(v.Addr+1, MaxViewText)) + "..."
		}
		if n == 0 {
			return `""`
		}
		return quoteText(read(v.Addr+1, n))
	case ViewChars:
		return quoteText(read(v.Addr, v.chars()))
	}
	b := read(v.Addr, v.Size())
	var n uint32
	for i := len(b) - 1; i >= 0; i-- {
		n = n<<8 | uint32(b[i])
	}
	switch v.Base {
	case BaseHex:
		return fmt.Sprintf("$%0*X", 2*len(b), n)
	case BaseBin:
		parts := make([]string, 0, len(b))
		for i := len(b) - 1; i >= 0; i-- {
			parts = append(parts, fmt.Sprintf("%08b", b[i]))
		}
		return "%" + strings.Join(parts, " ")
	case BaseBCD:
		var s strings.Builder
		for i := len(b) - 1; i >= 0; i-- {
			for _, nib := range [2]byte{b[i] >> 4, b[i] & 0x0F} {
				if nib > 9 {
					s.WriteByte('?') // not a decimal digit
				} else {
					s.WriteByte('0' + nib)
				}
			}
		}
		return s.String()
	}
	return strconv.FormatUint(uint64(n), 10)
}

// quoteText is the bytes as text between quotes, a byte that is no printable ASCII character
// shown as a dot.
func quoteText(b []byte) string {
	out := make([]byte, 0, len(b)+2)
	out = append(out, '"')
	for _, c := range b {
		if c < 0x20 || c >= 0x7F {
			c = '.'
		}
		out = append(out, c)
	}
	return string(append(out, '"'))
}

// ViewGroups is the engine's groups, in order. The slice and the groups in it are the
// engine's own: a surface changes a group's Collapsed, or a view's type, through them.
func (e *Engine) ViewGroups() []*ViewGroup { return e.views }

// ViewCount is how many views there are, in every group.
func (e *Engine) ViewCount() int {
	n := 0
	for _, g := range e.views {
		n += len(g.Views)
	}
	return n
}

// FindView is the view of a name (whatever the case of its letters), with its group.
func (e *Engine) FindView(name string) (*ViewGroup, *View) {
	for _, g := range e.views {
		for i := range g.Views {
			if strings.EqualFold(g.Views[i].Name, name) {
				return g, &g.Views[i]
			}
		}
	}
	return nil, nil
}

// SetView adds a view to a group, making the group if there is none of that name ("" is the
// default group). A view of the same name that there already is, in whichever group, is
// replaced, and moved if the group is another.
func (e *Engine) SetView(group string, v View) {
	if group == "" {
		group = DefaultViewName
		if g, old := e.FindView(v.Name); old != nil {
			group = g.Name // a change of type leaves it where it is
		}
	}
	if g, old := e.FindView(v.Name); old != nil {
		if strings.EqualFold(g.Name, group) {
			*old = v
			return
		}
		e.RemoveView(v.Name)
	}
	for _, g := range e.views {
		if strings.EqualFold(g.Name, group) {
			g.Views = append(g.Views, v)
			return
		}
	}
	e.views = append(e.views, &ViewGroup{Name: group, Views: []View{v}})
}

// RemoveView takes the view of a name away, and its group with it when that was its last. It
// reports whether there was one.
func (e *Engine) RemoveView(name string) bool {
	for gi, g := range e.views {
		for i := range g.Views {
			if !strings.EqualFold(g.Views[i].Name, name) {
				continue
			}
			g.Views = append(g.Views[:i], g.Views[i+1:]...)
			if len(g.Views) == 0 {
				e.views = append(e.views[:gi], e.views[gi+1:]...)
			}
			return true
		}
	}
	return false
}

// ClearViews takes every view away.
func (e *Engine) ClearViews() { e.views = nil }

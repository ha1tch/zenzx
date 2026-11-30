// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debug

import (
	"fmt"
	"strconv"
	"strings"
)

// Paged memory: a 128K's banks and a Next's 8K pages, reached whether or not the CPU can see
// them now. A machine that has them implements Pager beside MachineView; the engine then reads
// and writes a page by number, shows a view of a byte in a page, and watches one, through the
// same code paths as the CPU's 64K view, with the page as one more coordinate. An address is
// written PAGE:ADDR -- `mem 3:0000 64`, `view 7:1FF0 u16 as lives`, `watch DF:0100` -- the page
// and the offset both as any address is written: hex by default, $ or 0x for hex, # for decimal
// (the offset may be a symbol's name too). A page is a 16K bank, 0 to 7, on a 128K and an 8K
// page, 0 to DF, on a Next, and the offset runs to the end of whichever the machine has: the
// engine asks the machine how big a page is (PageInfo) and never assumes. Breakpoints stay on
// the CPU's view: a program runs where it is paged in.

// NoPage says an address is in the memory as the CPU sees it.
const NoPage = -1

// Pager is the optional capability of a MachineView with paged memory.
type Pager interface {
	// PageRead reads up to n bytes of a page from off; short when the page ends first.
	PageRead(page int, off uint16, n int) []byte
	// PageWrite writes data at off in a page; an error, and nothing written, when it does not fit.
	PageWrite(page int, off uint16, data []byte) error
	// PageInfo says how many pages there are, how many bytes each has, and what a page is called
	// (a bank on a 128K, a page on a Next).
	PageInfo() (count, size int, word string)
}

// ParsePageNumber reads a page number as an address is read: hexadecimal by default (3, 1F),
// `$1F` or `0x1F` the same, `#31` decimal. A Next has 224 pages, 0 to DF, which is why hex.
func ParsePageNumber(s string) (int, error) {
	s = strings.TrimSpace(s)
	base := 16
	switch {
	case strings.HasPrefix(s, "#"):
		base, s = 10, s[1:]
	case strings.HasPrefix(s, "$"):
		s = s[1:]
	case strings.HasPrefix(s, "0x"), strings.HasPrefix(s, "0X"):
		s = s[2:]
	}
	v, err := strconv.ParseUint(s, base, 16)
	if err != nil {
		return NoPage, fmt.Errorf("%q is not a page number (hex, or #ddd for decimal)", s)
	}
	return int(v), nil
}

// SplitPage takes the page off a PAGE:ADDR operand: the page number and the rest, or NoPage and
// the operand as it was when it has no page. A page is read by ParsePageNumber; what follows the
// colon is for the caller to read.
func SplitPage(tok string) (page int, rest string, err error) {
	i := strings.IndexByte(tok, ':')
	if i <= 0 {
		return NoPage, tok, nil
	}
	p, perr := ParsePageNumber(tok[:i])
	if perr != nil {
		return NoPage, tok, fmt.Errorf("page %q: not a number (hex, or #ddd for decimal)", tok[:i])
	}
	return p, tok[i+1:], nil
}

// ResolvePagedOperand reads PAGE:ADDR or ADDR, the ADDR a symbol's name or a number.
func ResolvePagedOperand(syms *Symbols, tok string) (page int, addr uint16, err error) {
	page, rest, err := SplitPage(tok)
	if err != nil {
		return NoPage, 0, err
	}
	addr, err = ResolveOperand(syms, rest)
	return page, addr, err
}

// PagedOperand is ResolvePagedOperand against the engine's symbols, checked against the
// machine's pages: a page the machine does not have is an error.
func (e *Engine) PagedOperand(tok string) (page int, addr uint16, err error) {
	page, addr, err = ResolvePagedOperand(e.syms, tok)
	if err != nil {
		return NoPage, 0, err
	}
	if page != NoPage {
		if err := e.checkPage(page, addr); err != nil {
			return NoPage, 0, err
		}
	}
	return page, addr, nil
}

// Pager is the machine's paged memory, when it has one.
func (e *Engine) Pager() (Pager, bool) {
	p, ok := e.m.(Pager)
	return p, ok
}

// HasPages reports whether the machine has paged memory the engine can reach.
func (e *Engine) HasPages() bool {
	p, ok := e.Pager()
	if !ok {
		return false
	}
	n, _, _ := p.PageInfo()
	return n > 0
}

// checkPage says whether a page and an offset in it exist on this machine.
func (e *Engine) checkPage(page int, off uint16) error {
	p, ok := e.Pager()
	if !ok {
		return fmt.Errorf("this machine has no paged memory")
	}
	count, size, word := p.PageInfo()
	if count == 0 {
		return fmt.Errorf("this machine has no paged memory")
	}
	if page >= count {
		return fmt.Errorf("no %s: the %ss are 0 to %X", PageName(word, page), word, count-1)
	}
	if int(off) >= size {
		return fmt.Errorf("%04X is past the end of %s, which has %04X bytes (0000 to %04X)", off, PageName(word, page), size, size-1)
	}
	return nil
}

// PageName writes a page for a message: "bank 3", "page DF". The number is hex, as it is typed;
// every message and label that names a page -- the debugger's, the loaders' (-binpage, the bin
// verb, Load Binary), the Hot Memory and Peek tabs' -- goes through here, so the page is
// written one way wherever the user reads it.
func PageName(word string, page int) string { return fmt.Sprintf("%s %X", word, page) }

// PageSize is how many bytes a page has on this machine (16K for a 128K's banks, 8K for a
// Next's pages), or 0 when the machine has no paged memory.
func (e *Engine) PageSize() int {
	p, ok := e.Pager()
	if !ok {
		return 0
	}
	_, size, _ := p.PageInfo()
	return size
}

// checkSpan is checkPage for a run of n bytes: nil when they all lie in the page.
func (e *Engine) checkSpan(page int, off uint16, n int) error {
	if err := e.checkPage(page, off); err != nil {
		return err
	}
	p, _ := e.Pager()
	_, size, word := p.PageInfo()
	if int(off)+n > size {
		return fmt.Errorf("%d bytes at %s would pass the end of %s (%04X is its last byte)", n, FormatPagedAddr(page, off), PageName(word, page), size-1)
	}
	return nil
}

// CheckViewSpan says whether a view of a page lies in the page: a number or a run of characters
// that began in a page and ended in the next would read the next page's bytes as its own, or
// padding, and show a value no byte of the machine holds. A view of the CPU's view is not checked.
func (e *Engine) CheckViewSpan(v View) error {
	if !v.Paged {
		return nil
	}
	return e.checkSpan(v.Page, v.Addr, v.Extent())
}

// PageRun is a stretch of a dump that lies in one page.
type PageRun struct {
	Page int
	Off  uint16
	Data []byte
}

// ReadPagedRuns reads n bytes from addr in a page, carrying on into the pages that follow when
// the page ends first, as the Peek tab does, and stops at the end of the last page. Each run is
// in one page, so a dump can label every row with the page it is in and the offset in it: bank 3
// offset 3FF8 is followed by bank 4 offset 0000, not by "3:4000".
func (e *Engine) ReadPagedRuns(page int, addr uint16, n int) []PageRun {
	p, ok := e.Pager()
	if !ok || page == NoPage {
		return []PageRun{{Page: NoPage, Off: addr, Data: e.ReadPaged(page, addr, n)}}
	}
	count, size, _ := p.PageInfo()
	var runs []PageRun
	off := int(addr)
	for n > 0 && page < count && off < size {
		take := min(n, size-off)
		runs = append(runs, PageRun{Page: page, Off: uint16(off), Data: p.PageRead(page, uint16(off), take)})
		n -= take
		page, off = page+1, 0
	}
	return runs
}

// Reader is a read function over the CPU's view (NoPage) or over a page: what the views, the
// watches and the renderers read through. A page the machine does not have reads as zeros.
func (e *Engine) Reader(page int) func(addr uint16, n int) []byte {
	if page == NoPage {
		return e.m.ReadMem
	}
	p, ok := e.Pager()
	if !ok {
		return func(_ uint16, n int) []byte { return make([]byte, n) }
	}
	return func(addr uint16, n int) []byte {
		b := p.PageRead(page, addr, n)
		if len(b) < n { // the page ended: pad, so a reader of a fixed width gets its width
			b = append(b, make([]byte, n-len(b))...)
		}
		return b
	}
}

// ReadPaged reads n bytes from addr in a page, or from the CPU's view when page is NoPage.
func (e *Engine) ReadPaged(page int, addr uint16, n int) []byte { return e.Reader(page)(addr, n) }

// WritePaged writes data at addr in a page, or in the CPU's view when page is NoPage.
func (e *Engine) WritePaged(page int, addr uint16, data []byte) error {
	if page == NoPage {
		e.m.WriteMem(addr, data)
		return nil
	}
	if err := e.checkPage(page, addr); err != nil {
		return err
	}
	p, _ := e.Pager()
	return p.PageWrite(page, addr, data)
}

// PageWord is what a page is called on this machine: bank, page, or "" with no paged memory.
func (e *Engine) PageWord() string {
	p, ok := e.Pager()
	if !ok {
		return ""
	}
	_, _, w := p.PageInfo()
	return w
}

// FormatPagedAddr writes an address with its page, PAGE:ADDR, or the address alone.
func FormatPagedAddr(page int, addr uint16) string {
	if page == NoPage {
		return fmt.Sprintf("%04X", addr)
	}
	return fmt.Sprintf("%X:%04X", page, addr)
}

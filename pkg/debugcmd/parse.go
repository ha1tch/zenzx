// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

// Package debugcmd is the command layer of the ZenZX debugger: it parses a
// line of text into a command and renders engine results as fixed-format
// text. One grammar and one renderer serve both surfaces (the standalone CLI
// and the in-ZenZX HUD), so a transcript from one matches the other.
package debugcmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ha1tch/zenzx/pkg/debug"
)

// Verb is a parsed command's kind.
type Verb int

const (
	VerbNone Verb = iota // empty line
	VerbBreak
	VerbWatch
	VerbStep
	VerbRun
	VerbRunTo
	VerbRegs
	VerbMem
	VerbDis
	VerbSet
	VerbReset
	VerbInfo
	VerbHelp
	VerbQuit
	VerbSym  // read a symbol file, count the symbols, forget them
	VerbView // show a variable, list the views, remove one
	VerbStop // stop a run when a variable reaches a value, or changes
)

// Command is a parsed command line.
type Command struct {
	Verb Verb
	// Addr is the primary address operand (break/watch/mem/dis/runto/set-mem).
	Addr uint16
	// HasAddr says whether Addr was given (break with no addr lists).
	HasAddr bool
	// Page is the RAM page Addr is in, when the operand was written PAGE:ADDR (debug.NoPage
	// otherwise): mem, dis, set (ADDR) and watch take one; break does not.
	Page int
	// Count is a repeat/length operand (step N, mem LEN, dis N).
	Count int
	// Delete marks a `-ADDR` form (break -ADDR, watch -ADDR).
	Delete bool
	// Reg and Value carry `set REG VALUE` or the target of `set (ADDR) VALUE`.
	Reg      string
	Value    uint16
	IsMem    bool // set (ADDR) VALUE rather than set REG VALUE
	HasValue bool
	// Args is the words after the verb, for the verbs whose operands are read when they are
	// run and not when they are parsed: sym (a file's path), view (a name or an address, a
	// type, a group) and stop (a view's words, an operator, a value).
	Args []string
}

// Parse turns a line into a Command. An unrecognised verb returns an error
// with the offending word; a recognised verb with a bad operand likewise.
func Parse(line string) (Command, error) {
	c, err := parse(line)
	if err != nil {
		return c, err
	}
	switch c.Verb {
	case VerbMem, VerbDis, VerbSet, VerbWatch, VerbBreak:
		// these read PAGE:ADDR and set Page themselves
	default:
		c.Page = debug.NoPage
	}
	return c, nil
}

func parse(line string) (Command, error) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return Command{Verb: VerbNone}, nil
	}
	verb := strings.ToLower(fields[0])
	args := fields[1:]

	switch verb {
	case "break", "b", "bp":
		return parseBreak(args)
	case "watch", "w":
		return parseWatch(args)
	case "step", "s":
		return parseStep(args)
	case "run", "r", "continue", "cont", "c":
		return parseRun(args)
	case "regs", "reg":
		return Command{Verb: VerbRegs}, nil
	case "mem", "m", "x":
		return parseMem(args)
	case "dis", "disasm", "u", "d":
		return parseDis(args)
	case "set":
		return parseSet(args)
	case "reset":
		return Command{Verb: VerbReset}, nil
	case "info", "i":
		return Command{Verb: VerbInfo}, nil
	case "help", "?", "h":
		return Command{Verb: VerbHelp}, nil
	case "quit", "q", "exit":
		return Command{Verb: VerbQuit}, nil
	case "sym", "symbols":
		return Command{Verb: VerbSym, Args: args}, nil
	case "view", "v":
		return Command{Verb: VerbView, Args: args}, nil
	case "stop":
		return Command{Verb: VerbStop, Args: args}, nil
	default:
		return Command{}, fmt.Errorf("unknown command %q (try 'help')", fields[0])
	}
}

// ParseFor is Parse for an engine: where a command takes an address, the name of one of the
// engine's symbols is taken for it (break main, mem score, run to loop, set (lives) 3). A name
// comes before a number, so a symbol called face is that symbol and not the address FACE,
// which $face or 0xface still is. The register of set REG VALUE is never a symbol.
func ParseFor(e *debug.Engine, line string) (Command, error) {
	fields := strings.Fields(line)
	if e == nil || e.SymbolCount() == 0 || len(fields) < 2 {
		return Parse(line)
	}
	verb := strings.ToLower(fields[0])
	switch verb {
	case "sym", "symbols", "view", "v", "stop", "step", "s":
		return Parse(line) // no addresses, or read when the command is run
	}
	for i := 1; i < len(fields); i++ {
		if verb == "set" && i == 1 && !strings.HasPrefix(fields[i], "(") {
			continue // a register
		}
		if i == 1 && len(fields) > 2 && strings.EqualFold(fields[i], "to") {
			continue // run to ADDR
		}
		fields[i] = withNames(e, fields[i])
	}
	return Parse(strings.Join(fields, " "))
}

// withNames resolves each name in an operand to its address through the engine's one shared
// resolver (debug.Engine.Operand): the operand itself, or what is inside -NAME, (NAME) and
// NAME..NAME. A token that is already a number, or a name the engine does not know, is left as
// it is for the parser to read. This keeps the punctuation the parser's grammar nests names in
// (break -main, set (score) 0, mem start..end), stripping it only to resolve the name inside.
func withNames(e *debug.Engine, tok string) string {
	if i := strings.Index(tok, ".."); i > 0 {
		return withNames(e, tok[:i]) + ".." + withNames(e, tok[i+2:])
	}
	pre, core, post := "", tok, ""
	if strings.HasPrefix(core, "-") {
		pre, core = "-", core[1:]
	}
	if strings.HasPrefix(core, "(") && strings.HasSuffix(core, ")") {
		pre, core, post = pre+"(", core[1:len(core)-1], ")"
	}
	// A page prefix (3:name) stays as it is; the name after it resolves.
	if page, rest, err := debug.SplitPage(core); err == nil && page != debug.NoPage {
		pre, core = pre+core[:len(core)-len(rest)], rest
	}
	// A token that starts like a name and that the table knows is that symbol -- so a symbol
	// called face wins over the address 0xFACE (which $face or 0xface still names). Anything
	// else (a number, or a name the table does not have) passes through for the parser to read.
	if core == "" || !debugNameStart(core[0]) {
		return tok
	}
	if addr, ok := e.Resolve(core); ok {
		return fmt.Sprintf("%s$%04X%s", pre, addr, post)
	}
	return tok
}

// debugNameStart says whether c can begin a symbol's name (the same test debug.Operand uses).
func debugNameStart(c byte) bool {
	return c == '_' || c == '.' || c == '@' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

func parseBreak(args []string) (Command, error) {
	if len(args) == 0 {
		return Command{Verb: VerbBreak}, nil // list
	}
	a := args[0]
	if page, _, _ := debug.SplitPage(strings.TrimPrefix(a, "-")); page != debug.NoPage {
		return Command{}, fmt.Errorf("break: a breakpoint is on the memory as the CPU sees it; %q names a page", a)
	}
	if strings.HasPrefix(a, "-") {
		addr, err := parseAddr(strings.TrimPrefix(a, "-"))
		if err != nil {
			return Command{}, err
		}
		return Command{Verb: VerbBreak, Addr: addr, HasAddr: true, Delete: true, Page: debug.NoPage}, nil
	}
	addr, err := parseAddr(a)
	if err != nil {
		return Command{}, err
	}
	return Command{Verb: VerbBreak, Addr: addr, HasAddr: true, Page: debug.NoPage}, nil
}

func parseWatch(args []string) (Command, error) {
	if len(args) == 0 {
		return Command{Verb: VerbWatch, Page: debug.NoPage}, nil // list
	}
	a := args[0]
	if strings.HasPrefix(a, "-") {
		page, addr, err := parsePagedAddr(strings.TrimPrefix(a, "-"))
		if err != nil {
			return Command{}, err
		}
		return Command{Verb: VerbWatch, Addr: addr, Page: page, HasAddr: true, Delete: true}, nil
	}
	page, addr, err := parsePagedAddr(a)
	if err != nil {
		return Command{}, err
	}
	return Command{Verb: VerbWatch, Addr: addr, Page: page, HasAddr: true}, nil
}

func parseStep(args []string) (Command, error) {
	n := 1
	if len(args) >= 1 {
		v, err := strconv.Atoi(args[0])
		if err != nil || v < 1 {
			return Command{}, fmt.Errorf("step count %q: want a positive integer", args[0])
		}
		n = v
	}
	return Command{Verb: VerbStep, Count: n}, nil
}

func parseRun(args []string) (Command, error) {
	if len(args) == 0 {
		return Command{Verb: VerbRun}, nil
	}
	// run ADDR / run to ADDR
	target := args[0]
	if strings.ToLower(args[0]) == "to" && len(args) >= 2 {
		target = args[1]
	}
	addr, err := parseAddr(target)
	if err != nil {
		return Command{}, err
	}
	return Command{Verb: VerbRunTo, Addr: addr, HasAddr: true}, nil
}

func parseMem(args []string) (Command, error) {
	if len(args) == 0 {
		return Command{}, fmt.Errorf("mem: want an address")
	}
	// mem ADDR..END or mem ADDR [LEN], the first address with a page or not (PAGE:ADDR..END)
	if strings.Contains(args[0], "..") {
		parts := strings.SplitN(args[0], "..", 2)
		page, start, err := parsePagedAddr(parts[0])
		if err != nil {
			return Command{}, err
		}
		end, err := parseAddr(parts[1])
		if err != nil {
			return Command{}, err
		}
		n := int(end) - int(start) + 1
		if n < 1 {
			n = 1
		}
		return Command{Verb: VerbMem, Addr: start, Page: page, HasAddr: true, Count: n}, nil
	}
	page, addr, err := parsePagedAddr(args[0])
	if err != nil {
		return Command{}, err
	}
	n := 64
	if len(args) >= 2 {
		v, err := strconv.Atoi(args[1])
		if err != nil || v < 1 {
			return Command{}, fmt.Errorf("mem length %q: want a positive integer", args[1])
		}
		n = v
	}
	return Command{Verb: VerbMem, Addr: addr, Page: page, HasAddr: true, Count: n}, nil
}

func parseDis(args []string) (Command, error) {
	c := Command{Verb: VerbDis, Count: 8, Page: debug.NoPage}
	if len(args) >= 1 {
		page, addr, err := parsePagedAddr(args[0])
		if err != nil {
			return Command{}, err
		}
		c.Addr = addr
		c.Page = page
		c.HasAddr = true
	}
	if len(args) >= 2 {
		v, err := strconv.Atoi(args[1])
		if err != nil || v < 1 {
			return Command{}, fmt.Errorf("dis count %q: want a positive integer", args[1])
		}
		c.Count = v
	}
	return c, nil
}

func parseSet(args []string) (Command, error) {
	if len(args) < 2 {
		return Command{}, fmt.Errorf("set: want REG VALUE or (ADDR) VALUE")
	}
	val, err := parseAddr(args[1])
	if err != nil {
		return Command{}, err
	}
	target := args[0]
	// set (ADDR) VALUE, the address with a page or not: set (3:0100) 5
	if strings.HasPrefix(target, "(") && strings.HasSuffix(target, ")") {
		page, addr, err := parsePagedAddr(strings.TrimSuffix(strings.TrimPrefix(target, "("), ")"))
		if err != nil {
			return Command{}, err
		}
		return Command{Verb: VerbSet, IsMem: true, Addr: addr, Page: page, HasAddr: true, Value: val, HasValue: true}, nil
	}
	return Command{Verb: VerbSet, Reg: strings.ToUpper(target), Value: val, HasValue: true, Page: debug.NoPage}, nil
}

// parsePagedAddr reads PAGE:ADDR or ADDR: the page as debug.ParsePageNumber reads it, hex like
// an address (debug.NoPage when there is none), the address as parseAddr reads it.
func parsePagedAddr(s string) (int, uint16, error) {
	page, rest, err := debug.SplitPage(s)
	if err != nil {
		return debug.NoPage, 0, err
	}
	addr, err := parseAddr(rest)
	return page, addr, err
}

// parseAddr is the one address reader, debug.ParseAddr: $hhhh/0xhhhh hex, #ddd decimal, %bbbb
// binary, a bare token hex, and a value over 0xFFFF refused rather than truncated. Symbol
// resolution is layered above it by withNames/Operand.
func parseAddr(s string) (uint16, error) { return debug.ParseAddr(s) }

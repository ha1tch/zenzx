// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package debugcmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/ha1tch/zenzx/pkg/debug"
)

// The sym and view commands. Their operands are read here, when they are run, and not by the
// parser: a file's path is not an address, and a view's name is kept as it was typed.

// execSym is sym: with a path, the symbol file there is read and its names are added to the
// engine's; alone, it says how many names there are; with "-", they are forgotten.
func execSym(e *debug.Engine, args []string) (string, error) {
	if len(args) == 0 {
		if n := e.SymbolCount(); n > 0 {
			return fmt.Sprintf(" %d symbol(s)", n), nil
		}
		return " no symbols (sym FILE reads a symbol file)", nil
	}
	if len(args) == 1 && args[0] == "-" {
		e.SetSymbols(nil)
		return " symbols forgotten", nil
	}
	path := strings.Join(args, " ")
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("sym: %v", err)
	}
	defer f.Close()
	n, err := e.AddSymbols(f)
	if err != nil {
		return "", fmt.Errorf("sym: %s: %v", path, err)
	}
	return fmt.Sprintf(" %d symbol(s) read from %s; %d name(s) in all", n, path, e.SymbolCount()), nil
}

// execView is view: alone, every view with its value; "-" forgets them all and -NAME (or
// -ADDR) one; otherwise the first word is what to show, a view's name, a symbol's or an address,
// and after it come a type (debug.ParseViewType), "as NAME" to call it something else and
// "in GROUP" to put it in a group. A view there already is keeps what the line does not mention.
func execView(e *debug.Engine, args []string) (string, error) {
	if len(args) == 0 {
		return listViews(e), nil
	}
	if args[0] == "-" && len(args) == 1 {
		n := e.ViewCount()
		e.ClearViews()
		return fmt.Sprintf(" %d view(s) removed", n), nil
	}
	if strings.HasPrefix(args[0], "-") {
		name := args[0][1:]
		if e.RemoveView(name) {
			return fmt.Sprintf(" view %s removed", name), nil
		}
		// by address: every view there
		if addr, addrErr := e.Operand(name); addrErr == nil {
			removed := 0
			for _, g := range append([]*debug.ViewGroup(nil), e.ViewGroups()...) {
				for _, v := range append([]debug.View(nil), g.Views...) {
					if v.Addr == addr && e.RemoveView(v.Name) {
						removed++
					}
				}
			}
			if removed > 0 {
				return fmt.Sprintf(" %d view(s) at %04X removed", removed, addr), nil
			}
		}
		return "", fmt.Errorf("view: no view %q", name)
	}

	v, err := setView(e, args)
	if err != nil {
		return "", err
	}
	return viewLine(e, v), nil
}

// readView parses a view line into the view it asks for, changing nothing: the engine is read
// but not written. It returns the view as it will be, the group to put it in, and the name a
// rename replaces ("" for none), so the caller commits with commitView once everything else on
// the line (a stop's operator and value) has been read too. This read-then-commit is why a
// refused line leaves nothing behind. The words are the view's, after the verb: what to show,
// then a type, as NAME and in GROUP.
func readView(e *debug.Engine, args []string) (v debug.View, group, replaces string, err error) {
	// What to show: a view there is, a symbol, or an address.
	if _, old := e.FindView(args[0]); old != nil {
		v = *old
	} else {
		word := args[0]
		page, addr, addrErr := e.PagedOperand(word)
		if addrErr != nil {
			if _, rest, perr := debug.SplitPage(word); perr == nil && rest != word {
				return v, "", "", fmt.Errorf("view: %v", addrErr) // a page that is wrong says why
			}
			return v, "", "", fmt.Errorf("view: %q is not a view, a symbol or an address", word)
		}
		v = debug.View{Addr: addr, Name: "$" + debug.FormatPagedAddr(page, addr), Len: debug.DefaultViewLen,
			Paged: page != debug.NoPage, Page: max(page, 0)}
		// A view made from a name remembers the name it was made from, so it follows the symbol
		// when the table changes (SyncSymbols). A bare address leaves Symbol empty. A view in a
		// page is of the page's bytes, which no symbol names: it keeps its address.
		_, bare, _ := debug.SplitPage(word)
		if !v.Paged && bare != "" && debugNameStart(bare[0]) {
			if _, isName := e.Resolve(bare); isName {
				v.Symbol = bare
			}
		}
		// Its shown name: the label of the address, as the symbol file spells it; a symbol that
		// is no label (a constant) as it was typed; an address with no name, the address.
		if label, has := e.Label(addr); has && !v.Paged {
			v.Name = label
			if v.Symbol == "" {
				v.Symbol = label
			}
		} else if v.Symbol != "" {
			v.Name = word
		}
	}
	wasName := v.Name

	rest, err := debug.ParseViewType(args[1:], &v)
	if err != nil {
		return v, "", "", fmt.Errorf("view: %v", err)
	}
	for len(rest) > 0 {
		word := strings.ToLower(rest[0])
		switch {
		case word == "as" && len(rest) > 1:
			v.Name = rest[1]
			rest = rest[2:]
		case word == "in" && len(rest) > 1:
			group = strings.Join(rest[1:], " ") // a group's name may be several words
			rest = nil
		default:
			return v, "", "", fmt.Errorf("view: %q is not a type, nor as NAME, nor in GROUP", rest[0])
		}
		if rest, err = debug.ParseViewType(rest, &v); err != nil {
			return v, "", "", fmt.Errorf("view: %v", err)
		}
	}
	if err := e.CheckViewSpan(v); err != nil {
		return v, "", "", fmt.Errorf("view: %v", err)
	}
	if v.Name != wasName {
		if _, taken := e.FindView(v.Name); taken != nil {
			return v, "", "", fmt.Errorf("view: there is already a view called %s", v.Name)
		}
		if g, old := e.FindView(wasName); old != nil { // a rename: the old name goes on commit
			if group == "" {
				group = g.Name
			}
			replaces = wasName
		}
	}
	return v, group, replaces, nil
}

// commitView writes the view readView produced: it drops the name a rename replaced (if any)
// and stores the view. Nothing here can fail, so a line is fully parsed before anything changes.
func commitView(e *debug.Engine, v debug.View, group, replaces string) debug.View {
	if replaces != "" {
		e.RemoveView(replaces)
	}
	e.SetView(group, v)
	_, stored := e.FindView(v.Name)
	return *stored
}

// setView is readView then commitView, for a view line that carries nothing after the view.
func setView(e *debug.Engine, args []string) (debug.View, error) {
	v, group, replaces, err := readView(e, args)
	if err != nil {
		return v, err
	}
	return commitView(e, v, group, replaces), nil
}

// viewLine is one view as the list writes it, with its stop condition if it has one.
func viewLine(e *debug.Engine, v debug.View) string {
	line := fmt.Sprintf("  %-12s %-6s %-10s = %s", v.Name, v.Where(), v.TypeString(), e.FormatView(v))
	if v.Stop.Armed() {
		line += "   (stops when it " + v.StopString() + ")"
	}
	return line
}

// listViews is every view with its value, under its group's name.
func listViews(e *debug.Engine) string {
	if e.ViewCount() == 0 {
		return " no views (view ADDR [TYPE] [as NAME] [in GROUP] shows a variable)"
	}
	var lines []string
	for _, g := range e.ViewGroups() {
		lines = append(lines, " "+g.Name+":")
		for _, v := range g.Views {
			lines = append(lines, viewLine(e, v))
		}
	}
	return strings.Join(lines, "\n")
}

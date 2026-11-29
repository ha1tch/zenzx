// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"fmt"
	"regexp"
	"strings"
)

// DZRP/DZENRP listener flags and the launch.json clipboard config (docs/proposals/dzenrp.md
// section 3). The listener is off by default; -dzrp turns it on. One port per machine from a base
// (default 14000), distinct from -listen's link ports. -dzrp-plain advertises plain DZRP with the
// DZENRP extensions off.

const (
	// dzrpBasePort is the default base port for the DZRP listeners: machine 1 on 14000, machine 2
	// on 14001, and so on. It is DeZog's own default for remoteType "dzrp", and distinct from the
	// link's -listen ports.
	dzrpBasePort = 14000
)

const dzrpHelp = "Serve the DZRP/DZENRP remote-debug protocol so DeZog (the VS Code extension) can attach: on turns the listeners on, off (the default) leaves them off. One port per machine from -dzrp-port."

const dzrpPortHelp = "Base TCP port for the DZRP listeners when -dzrp is on: machine 1 on this port, machine 2 on the next, and so on (default 14000, DeZog's own default). Distinct from -listen's link ports."

const dzrpHostHelp = "Host the DZRP listeners bind to (default 127.0.0.1). Localhost by default, since a debugger is a local tool."

const dzrpPlainHelp = "Advertise plain DZRP only, with the DZENRP extensions (machine selection and introspection) switched off. A stock DeZog works either way; this is for a client that misbehaves when it sees the extension commands."

const dzrpConfigHelp = "Print the DeZog launch.json configuration for the running machines and exit, instead of starting the emulator: one configuration per machine (DeZog takes one session per VS Code window, so a second machine is a second window). The same text the Help and Tools > Developer > Copy DeZog config menu item copies to the clipboard; Write DeZog config... there is -dzrp-config-dir."

const dzrpConfigDirHelp = "Write the DeZog configuration into DIR/.vscode/launch.json and exit, instead of printing it: ZenZX's own entries from an earlier run are replaced, every other entry in the file is kept as it is. DIR is the project folder; its .sld, the .bin beside it and the entry and stack labels are filled in when the folder has exactly one .sld, placeholders otherwise."

const dzrpLogHelp = "Log every DZRP command received and every response and notification sent, to stderr, with the command name, sequence number and payload. For diagnosing a client (DeZog or another) that sees unexpected bytes; off by default."

const dzrpBreakHelp = "With -dzrp on, start each served machine halted at its entry and keep it halted until the debugger continues or steps it (DeZog's attach model), instead of free-running the CPU underneath the debugger. On by default when -dzrp is on; -dzrp-break=false lets the machine run freely while debugged."

// dzrpPorts returns the listener port for each of n machines from a base port: base, base+1, ...
// base+n-1.
func dzrpPorts(base, n int) []int {
	ports := make([]int, n)
	for i := range ports {
		ports[i] = base + i
	}
	return ports
}

// launchHints are the project-specific values of a launch configuration: the SLD, the binary
// and the two labels. Empty fields are printed as placeholders with a comment telling the
// developer what to put there; projectHints fills them from a project folder where it can.
type launchHints struct {
	sld, bin, exec, stack string
}

// placeholders is what the configuration says where projectHints found nothing.
var placeholders = launchHints{sld: "prog.sld", bin: "prog.bin", exec: "main", stack: "stack_top"}

// launchEntry is one machine's launch configuration, indented for the configurations array.
// Besides the connection it carries the keys of the complete workflow (launch.json is JSON with
// comments, which VS Code and DeZog read): the sjasmplus SLD that zenas and zendis write with
// `--sld`, which gives DeZog the labels and source lines; loadObjs + execAddress, which make
// DeZog load the assembled binary into the machine itself (WRITE_MEM and SET_REGISTER over the
// wire, so ZenZX needs no -bin); topOfStack for the call stack; and startAutomatically false,
// which pairs with -dzrp-break. A `load` of a .sna/.z80 is the alternative to loadObjs, as a
// comment. Paths are relative to rootFolder and DeZog refuses to launch if one is missing.
func launchEntry(index int, model, host string, port int, h launchHints) string {
	or := func(v, def string) string {
		if v == "" {
			return def
		}
		return v
	}
	var b strings.Builder
	fmt.Fprintf(&b, "    {\n")
	fmt.Fprintf(&b, "      \"type\": \"dezog\",\n")
	fmt.Fprintf(&b, "      \"request\": \"launch\",\n")
	fmt.Fprintf(&b, "      \"name\": %q,\n", launchName(index, model))
	fmt.Fprintf(&b, "      \"rootFolder\": \"${workspaceFolder}\",\n")
	// DeZog connects to an external DZRP server through its "cspect" remote type (the CSpect
	// DeZog plugin speaks DZRP over this socket, and ZenZX serves the same protocol). "dzrp" is
	// not a remoteType DeZog accepts -- it is the transport, not a user-facing remote.
	fmt.Fprintf(&b, "      \"remoteType\": \"cspect\",\n")
	fmt.Fprintf(&b, "      \"cspect\": { \"hostname\": %q, \"port\": %d },\n", host, port)
	if h.sld == "" {
		fmt.Fprintf(&b, "      // Labels and source lines: the SLD zenas writes with --sld (zendis --sld for a binary).\n")
	}
	fmt.Fprintf(&b, "      \"sjasmplus\": [{ \"path\": %q }],\n", or(h.sld, placeholders.sld))
	if h.bin == "" {
		fmt.Fprintf(&b, "      // DeZog loads the binary into the machine at start; the machine itself needs no -bin.\n")
		fmt.Fprintf(&b, "      // For a .sna or .z80 use \"load\": \"prog.sna\" instead of loadObjs and execAddress.\n")
	}
	fmt.Fprintf(&b, "      \"loadObjs\": [{ \"path\": %q, \"start\": %q }],\n", or(h.bin, placeholders.bin), or(h.exec, placeholders.exec))
	fmt.Fprintf(&b, "      \"execAddress\": %q,\n", or(h.exec, placeholders.exec))
	if h.stack == "" {
		fmt.Fprintf(&b, "      // The label of the stack's top, so the Call Stack ends where the program's stack starts.\n")
	}
	fmt.Fprintf(&b, "      \"topOfStack\": %q,\n", or(h.stack, placeholders.stack))
	fmt.Fprintf(&b, "      // Stay stopped at the entry until Continue or Step (the machine is held by -dzrp-break).\n")
	fmt.Fprintf(&b, "      \"startAutomatically\": false\n")
	fmt.Fprintf(&b, "    }")
	return b.String()
}

// launchName is the configuration's name for machine index (0-based) of the model: the name a
// merge recognises as ZenZX's own, so a rerun replaces it and leaves every other entry alone.
func launchName(index int, model string) string {
	return fmt.Sprintf("ZenZX machine %d (%s)", index+1, model)
}

// launchNameRe matches the names launchName makes, whatever the model.
var launchNameRe = regexp.MustCompile(`^ZenZX machine [0-9]+ \(`)

// launchEntries is one launchEntry per machine; models names each machine's model and defaults
// to 48K.
func launchEntries(host string, ports []int, models []string, h launchHints) []string {
	out := make([]string, len(ports))
	for i, port := range ports {
		model := "48K"
		if i < len(models) {
			model = models[i]
		}
		out[i] = launchEntry(i, model, host, port, h)
	}
	return out
}

// launchJSON builds a whole DeZog launch.json for the running machines: one configuration per
// machine, so a stock DeZog opens one window per machine (DeZog allows one session per VS Code
// window and refuses a second, which is why there is no compound). host and ports are where the
// listeners are. It is the text -dzrp-config prints and the clipboard copies.
func launchJSON(host string, ports []int, models []string) string {
	return launchJSONWith(host, ports, models, launchHints{})
}

// launchJSONWith is launchJSON with the project's own values filled in.
func launchJSONWith(host string, ports []int, models []string, h launchHints) string {
	var b strings.Builder
	b.WriteString("{\n")
	b.WriteString("  \"version\": \"0.2.0\",\n")
	b.WriteString("  \"configurations\": [\n")
	b.WriteString(strings.Join(launchEntries(host, ports, models, h), ",\n"))
	b.WriteString("\n  ]\n}\n")
	return b.String()
}

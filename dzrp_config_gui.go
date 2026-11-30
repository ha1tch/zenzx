// Copyright (c) 2026 haitch
//go:build !headless

// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ha1tch/zenui"
	"github.com/ha1tch/zenzx/pkg/settingsconfig"
)

// The DeZog launch.json configuration the "Help and Tools > Developer > Copy DeZog config" menu item
// copies to the clipboard (docs/proposals/dzenrp.md section 3). The listeners store it here when
// -dzrp is on; the menu row reads it. The -dzrp-config flag prints the same text from the CLI, so
// the configuration is reachable with or without the menu.

// dzrpLaunchConfig is the stored launch.json for the running machines, empty when -dzrp is off;
// dzrpListening is where the listeners are, for writing the configuration into a project.
var (
	dzrpLaunchConfig string
	dzrpListening    struct {
		host   string
		ports  []int
		models []string
	}
)

// attachDZRPConfig stores the launch.json for the running machines so the Help and Tools menu's
// "Copy DeZog config" item can put it on the clipboard, and where the listeners are so
// "Write DeZog config..." can merge it into a project's .vscode/launch.json. deck is
// accepted for the signature the caller uses in both single and -multi runs; the config is the
// same text for the whole dock.
func attachDZRPConfig(deck *machineDeck, host string, ports []int, models []string) {
	dzrpLaunchConfig = launchJSON(host, ports, models)
	dzrpListening.host, dzrpListening.ports, dzrpListening.models = host, ports, models
}

// detachDZRPConfig takes the configuration away when the service stops: the rows go back to
// disabled, since there is nothing to copy or write.
func detachDZRPConfig() {
	dzrpLaunchConfig = ""
	dzrpListening.host, dzrpListening.ports, dzrpListening.models = "", nil, nil
}

// DZRPLaunchConfig returns the stored DeZog configuration, or "" when -dzrp is off. The menu item
// copies it to the clipboard; an empty string means there is nothing to copy (the item is then
// absent or disabled).
func DZRPLaunchConfig() string { return dzrpLaunchConfig }

// writeDZRPConfigAt merges the running machines' configuration into the project the chosen
// path is in: the Save dialog names a file, and the project folder is its folder (or the folder
// above it when the person went into .vscode themselves). Returns the file written.
func writeDZRPConfigAt(chosen string) (string, error) {
	dir := filepath.Dir(chosen)
	if filepath.Base(dir) == ".vscode" {
		dir = filepath.Dir(dir)
	}
	return writeLaunchFile(dir, dzrpListening.host, dzrpListening.ports, dzrpListening.models)
}

// openWriteDZRPConfigDialog opens the file browser on the project folder: the person goes to
// the folder with the .asm and the .sld and saves; the file is always .vscode/launch.json there.
func (b *appMenuBar) openWriteDZRPConfigDialog() {
	b.openProjectDialog("Write DeZog configuration into the project folder")
	b.dialogKind = dialogWriteDZRPConfig
}

// openProjectDialog is the browser the two DeZog rows share, with its title.
func (b *appMenuBar) openProjectDialog(title string) {
	b.diskDialog = zenui.NewDialog(zenui.DialogConfig{
		Mode:               zenui.ModeSave,
		Title:              title,
		StartDir:           zenui.OSFS{}.UserHome(),
		Name:               "launch.json",
		Filters:            []string{"json"},
		DefaultExt:         "json",
		FS:                 zenui.OSFS{},
		NoOverwriteConfirm: true, // the merge keeps what is there; nothing is overwritten
	})
}

// openInVSCodeDialog is Write DeZog config... followed by opening the project in VS Code: the
// same browser; the end writes the file and runs the VS Code command with -n and the folder.
func (b *appMenuBar) openInVSCodeDialog() {
	b.openProjectDialog("Open the project folder in VS Code")
	b.dialogKind = dialogOpenInVSCode
}

// openInVSCodeChosen writes the configuration into the project and opens it in VS Code, in a
// new window (-n), with the command the person set: the one on the PATH, or an instance of
// its own (a path, or a command with --user-data-dir and the like). The command is split on
// spaces, a quoted part staying one word, so flags in the setting reach VS Code.
func (b *appMenuBar) openInVSCodeChosen(zx *ZenZX, chosen string) {
	path, err := writeDZRPConfigAt(chosen)
	if err != nil {
		zx.notice("The DeZog configuration could not be written: %v", err)
		return
	}
	dir := filepath.Dir(filepath.Dir(path)) // .vscode/launch.json -> the project
	words := splitCommand(b.vscodeCommand)
	if len(words) == 0 {
		words = []string{settingsconfig.DefaultVSCodeCommand}
	}
	args := append(words[1:], "-n", dir)
	cmd := exec.Command(words[0], args...)
	detachCommand(cmd) // its own session: it outlives ZenZX
	if err := cmd.Start(); err != nil {
		zx.notice("VS Code could not be started (%s): %v", words[0], err)
		return
	}
	go func() { _ = cmd.Wait() }() // let it go; the window outlives the menu
	zx.notice("DeZog configuration written; VS Code is opening %s", filepath.Base(dir))
}

// savedVSCodeCommand is what the settings file keeps for the VS Code command: nothing for the
// default, and never the -vscode switch of one run.
func (b *appMenuBar) savedVSCodeCommand() string {
	if b.vscodeFlag || b.vscodeCommand == settingsconfig.DefaultVSCodeCommand {
		return ""
	}
	return b.vscodeCommand
}

// splitCommand splits a command line on spaces, keeping a part in double or single quotes as
// one word (the quotes dropped), so a path with a space in it can be quoted.
func splitCommand(s string) []string {
	var out []string
	var cur strings.Builder
	inWord, quote := false, byte(0)
	flush := func() {
		if inWord {
			out = append(out, cur.String())
			cur.Reset()
			inWord = false
		}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else {
				cur.WriteByte(c)
			}
		case c == '"' || c == '\'':
			quote = c
			inWord = true
		case c == ' ' || c == '\t':
			flush()
		default:
			cur.WriteByte(c)
			inWord = true
		}
	}
	flush()
	return out
}

// writeDZRPConfigChosen is the dialog's end: merge, and say where it went.
func (b *appMenuBar) writeDZRPConfigChosen(zx *ZenZX, chosen string) {
	path, err := writeDZRPConfigAt(chosen)
	if err != nil {
		zx.notice("The DeZog configuration could not be written: %v", err)
		return
	}
	zx.notice("DeZog configuration written to %s", path)
}

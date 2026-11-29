// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

//go:build !headless

package zenzx

import (
	"strings"
	"testing"

	"github.com/ha1tch/zenzx/pkg/settingsconfig"
)

// The VS Code command is split on spaces with quoted parts kept whole, so a setting such as
// `code --user-data-dir "/home/me/my vscode"` reaches VS Code as three words.
func TestSplitCommandKeepsQuotedParts(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"code", "code"},
		{"  code  -n ", "code|-n"},
		{`code --user-data-dir "/home/me/my vscode" --extensions-dir ext`, "code|--user-data-dir|/home/me/my vscode|--extensions-dir|ext"},
		{`'/opt/VS Code/code' --wait`, "/opt/VS Code/code|--wait"},
		{"", ""},
	} {
		if got := strings.Join(splitCommand(tc.in), "|"); got != tc.want {
			t.Errorf("splitCommand(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// The settings file keeps the VS Code command only when it is not the default, and never the
// -vscode switch of one run.
func TestVSCodeCommandSaved(t *testing.T) {
	b := &appMenuBar{vscodeCommand: settingsconfig.DefaultVSCodeCommand}
	if got := b.savedVSCodeCommand(); got != "" {
		t.Errorf("the default is saved as %q, want nothing", got)
	}
	b.vscodeCommand = "/opt/code --user-data-dir /tmp/ud"
	if got := b.savedVSCodeCommand(); got != b.vscodeCommand {
		t.Errorf("a set command is saved as %q", got)
	}
	b.vscodeFlag = true
	if got := b.savedVSCodeCommand(); got != "" {
		t.Errorf("the -vscode switch is saved as %q, want nothing", got)
	}
	var s *settingsconfig.Settings
	if s.VSCodeCommandLine() != settingsconfig.DefaultVSCodeCommand {
		t.Errorf("nil settings give %q", s.VSCodeCommandLine())
	}
	s = &settingsconfig.Settings{VSCodeCommand: "  /opt/code  "}
	if s.VSCodeCommandLine() != "/opt/code" {
		t.Errorf("settings give %q", s.VSCodeCommandLine())
	}
}

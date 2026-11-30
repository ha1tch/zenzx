//go:build !headless

// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"strings"
	"testing"

	"github.com/ha1tch/zenui"
)

// The DeZog configuration rows (Copy, Write, Open in VS Code) are disabled when nothing serves
// DZRP -- a program started with no flags -- and the Developer menu's Start DeZog server row
// starts the service on the running machines, which enables them; Stop disables them again. The
// rows used to be enabled only by -dzrp on at launch, so from an installer's shortcut they were
// always off and nothing in the window could turn them on.
func TestDeveloperMenuStartsAndStopsTheDeZogServer(t *testing.T) {
	zx := testZX()
	b, err := newAppMenuBar(zx, "./custom-roms", zenui.ThemeDark, "48k", nil, "")
	if err != nil {
		t.Fatalf("newAppMenuBar: %v", err)
	}
	defer b.text.Unload()
	detachDZRPConfig()
	t.Cleanup(detachDZRPConfig)

	svc := &dzrpService{host: "127.0.0.1", port: 0} // port 0: whatever is free
	t.Cleanup(svc.Stop)
	var notices []string
	b.dzrpServing = svc.On
	b.toggleDZRP = func(zx *ZenZX) {
		if svc.On() {
			svc.Stop()
			notices = append(notices, "stopped")
			return
		}
		if err := svc.Start([]*ZenZX{zx}, []string{"48k"}, false); err != nil {
			t.Fatal(err)
		}
		notices = append(notices, strings.Join(svc.Addrs(), ","))
	}

	rows := func() []zenui.Item {
		b.openLogoMenu(800)
		return b.logoMenu.Items()[helpRow(t, b, "Developer")].SubItems
	}
	r := rows()
	if r[5].Label != "Start DeZog server" || r[5].Disabled {
		t.Fatalf("the server row is %+v, want Start DeZog server, enabled", r[5])
	}
	for i := 6; i <= 8; i++ {
		if !r[i].Disabled {
			t.Errorf("%s is enabled with nothing serving", r[i].Label)
		}
	}

	b.handleLogoMenuResult(zx, helpRow(t, b, "Developer"), 5)
	if !svc.On() || len(notices) != 1 || !strings.HasPrefix(notices[0], "127.0.0.1:") {
		t.Fatalf("Start did not start the service: on=%v notices=%q", svc.On(), notices)
	}
	if DZRPLaunchConfig() == "" || !strings.Contains(DZRPLaunchConfig(), notices[0][len("127.0.0.1:"):]) {
		t.Errorf("the configuration after Start does not name the port served:\n%s", DZRPLaunchConfig())
	}
	if svc.Held(zx) {
		t.Error("a machine served from the menu is held; it was running and should go on")
	}
	r = rows()
	if r[5].Label != "Stop DeZog server" {
		t.Errorf("the server row after Start is %q, want Stop DeZog server", r[5].Label)
	}
	for i := 6; i <= 8; i++ {
		if r[i].Disabled {
			t.Errorf("%s is disabled while serving", r[i].Label)
		}
	}

	b.handleLogoMenuResult(zx, helpRow(t, b, "Developer"), 5)
	if svc.On() || DZRPLaunchConfig() != "" {
		t.Errorf("Stop left the service on (%v) or the configuration in place (%q)", svc.On(), DZRPLaunchConfig())
	}
	r = rows()
	if r[5].Label != "Start DeZog server" || !r[6].Disabled || !r[7].Disabled || !r[8].Disabled {
		t.Errorf("after Stop the rows are %+v, want Start and three disabled rows", r[5:])
	}
}

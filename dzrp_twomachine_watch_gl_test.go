// Copyright (c) 2026 haitch
//go:build gl_probe

package zenzx

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/ha1tch/zenui"
	"github.com/ha1tch/zenzx/pkg/dzrpclient"
)

// TestGLTwoMachinesWatches renders the debugger of two machines served to two debug clients at
// once -- what -multi 2:48k,128k with -dzrp on gives a developer -- each with its own watches:
// the machine's own (a view on RESULT from its symbol file, set in its HUD) and the client's
// (CMD_ADD_WATCHPOINT over each machine's own socket, which lands in the "Remote Debugger"
// group). One PNG per machine, HUD panel and Watches window together, under ZENZX_SHOT_DIR.
//
//	DISPLAY=:99 LIBGL_ALWAYS_SOFTWARE=1 ZENZX_GL_TESTS=1 ZENZX_SHOT_DIR=/tmp/shots \
//	  go test -tags "gl_probe" -run TestGLTwoMachinesWatches -v .
func TestGLTwoMachinesWatches(t *testing.T) {
	if os.Getenv("ZENZX_GL_TESTS") == "" {
		t.Skip("ZENZX_GL_TESTS is not set: this test opens a window")
	}
	prog := os.Getenv("ZENZX_PROBE_PROGRAM") // nested.bin, with nested.sym beside it
	if prog == "" {
		t.Skip("ZENZX_PROBE_PROGRAM is not set")
	}
	sym := prog[:len(prog)-len(filepath.Ext(prog))] + ".sym"

	runtime.LockOSThread()
	rl.SetTraceLogLevel(rl.LogNone)
	rl.InitWindow(1000, 720, "ZenZX two machines")
	t.Cleanup(rl.CloseWindow)
	w, h := int(rl.GetScreenWidth()), int(rl.GetScreenHeight())

	type machine struct {
		zx      *ZenZX
		model   string
		watches []uint16 // the client's watchpoints
		views   []string // the machine's own debugger lines
		frames  int      // frames run before the picture, so the two differ
	}
	// Disjoint lists on purpose: nothing a machine watches is watched on the other.
	ms := []*machine{
		{zx: NewZenZX(AudioBackendOto), model: "48K", watches: []uint16{0x8034},
			views: []string{"view RESULT u8", "view MYSTACK u16"}, frames: 0},
		{zx: NewZenZX(AudioBackendOto), model: "128K", watches: []uint16{0xA000, 0xA001, 0x5C78},
			views: []string{"view A000 u16 as COUNTER", "view 5C78 u8 as FRAMES"}, frames: 3},
	}
	rom := func(name string) []byte {
		b, err := resolveROMBytes(name, "./rom")
		if err != nil {
			t.Fatalf("rom %s: %v", name, err)
		}
		return b
	}
	if err := ms[1].zx.Load128KROMBytes(rom("128-0.rom"), rom("128-1.rom")); err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		if err := m.zx.LoadBIN(prog, 0x8000, 0x8000); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < m.frames; i++ {
			m.zx.RunFrame()
		}
	}

	// One listener per machine, as -dzrp on gives, and one client per machine adding its
	// watchpoints over its own socket.
	ls, err := startDZRPListeners([]*ZenZX{ms[0].zx, ms[1].zx}, "127.0.0.1", []int{0, 0}, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, l := range ls {
			l.Close()
		}
	})
	for i, m := range ms {
		_, portStr, _ := net.SplitHostPort(ls[i].Addr())
		port, _ := strconv.Atoi(portStr)
		c, err := dzrpclient.Dial(net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		if _, err := c.Init(2, 2, 0, "DeZog-like client "+strconv.Itoa(i+1)); err != nil {
			t.Fatal(err)
		}
		for _, a := range m.watches {
			if errByte, err := c.AddWatchpoint(a, 1, 2); err != nil || errByte != 0 {
				t.Fatalf("machine %d AddWatchpoint %04X: err=%v errByte=%d", i+1, a, err, errByte)
			}
		}
	}
	time.Sleep(150 * time.Millisecond)

	ground := zenui.Colour{R: 30, G: 30, B: 46, A: 0xff}
	for i, m := range ms {
		hud, err := newDebugHUD(m.zx)
		if err != nil {
			t.Fatal(err)
		}
		hud.AttachMachine(m.zx, fmt.Sprintf("Machine %d - %s", i+1, m.model))
		hud.Toggle()                                          // open, as Alt+D does
		hud.animStart = time.Now().Add(-2 * menuBarSlideTime) // the slide-in is over: panel fully up
		hud.UpdateAnim()
		hud.run("sym " + sym)
		for _, line := range m.views {
			hud.run(line)
		}
		hud.run("regs")
		if !hud.WatchesShown() {
			hud.ToggleWatches()
		}
		rl.BeginDrawing()
		rl.ClearBackground(rl.NewColor(ground.R, ground.G, ground.B, ground.A))
		hud.Draw(w, h)
		hud.DrawWatches(w, h)
		rl.DrawRenderBatchActive()
		img := rl.LoadImageFromScreen()
		rl.EndDrawing()

		var names []string
		for _, g := range hud.cur.e.ViewGroups() {
			for _, v := range g.Views {
				names = append(names, g.Name+"/"+v.Name)
			}
		}
		t.Logf("machine %d (%s) views: %v", i+1, m.model, names)
		wantRemote := len(m.watches)
		gotRemote := 0
		for _, g := range hud.cur.e.ViewGroups() {
			if g.Name == "Remote Debugger" {
				gotRemote = len(g.Views)
			}
		}
		if gotRemote != wantRemote {
			t.Errorf("machine %d: %d Remote Debugger views, want %d", i+1, gotRemote, wantRemote)
		}
		if dir := os.Getenv("ZENZX_SHOT_DIR"); dir != "" {
			_ = os.MkdirAll(dir, 0o755)
			p := filepath.Join(dir, fmt.Sprintf("two_machines_watches_%d.png", i+1))
			rl.ExportImage(*img, p)
			t.Logf("wrote %s", p)
		}
		rl.UnloadImage(img)
		hud.text.Unload()
	}
}

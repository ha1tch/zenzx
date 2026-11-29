// Copyright (c) 2026 haitch
//go:build gl_probe

package zenzx

import (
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

// TestGLDZRPWatchSyncRendersInHUD is the visual proof of watch sync between the debug CLIENT and
// the debug SERVER: a DZRP client (the Go client, standing in for DeZog) adds a watchpoint over a
// real socket, and it appears in ZenZX's own HUD Watches window -- because the DZRP transport and
// the HUD share one engine per machine. The window is rendered and exported to a PNG.
//
//	DISPLAY=:99 LIBGL_ALWAYS_SOFTWARE=1 ZENZX_GL_TESTS=1 ZENZX_SHOT_DIR=/tmp/shots \
//	  go test -tags "headless gl_probe" -run TestGLDZRPWatchSync -v .
func TestGLDZRPWatchSyncRendersInHUD(t *testing.T) {
	if os.Getenv("ZENZX_GL_TESTS") == "" {
		t.Skip("ZENZX_GL_TESTS is not set: this test opens a window")
	}
	runtime.LockOSThread()
	rl.SetTraceLogLevel(rl.LogNone)
	rl.InitWindow(1000, 700, "ZenZX watch sync")
	t.Cleanup(rl.CloseWindow)
	w, h := int(rl.GetScreenWidth()), int(rl.GetScreenHeight())

	_, zx := newTestBar(t, nil, "")
	hud, err := newDebugHUD(zx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { hud.text.Unload() })

	// Put a recognisable value where the client will watch, so the window shows a live value.
	zx.Debug().WriteMem(0xC000, []byte{0x2A, 0x00})

	// Stand up a real DZRP listener on this machine and have a client add a watchpoint over the
	// socket -- exactly what DeZog does with CMD_ADD_WATCHPOINT. The watch lands in the shared
	// engine as a View in the "Remote Debugger" group, which is what the HUD draws.
	ls, err := startDZRPListeners([]*ZenZX{zx}, "127.0.0.1", []int{0}, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, l := range ls {
			l.Close()
		}
	})
	_, portStr, _ := net.SplitHostPort(ls[0].Addr())
	port, _ := strconv.Atoi(portStr)
	c, err := dzrpclient.Dial(net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	if _, err := c.Init(2, 2, 0, "dezog-ish"); err != nil {
		t.Fatal(err)
	}
	// Add a write watchpoint at 0xC000, 1 byte (access 2 = write), the way DeZog would.
	if errByte, err := c.AddWatchpoint(0xC000, 1, 2); err != nil || errByte != 0 {
		t.Fatalf("AddWatchpoint err=%v errByte=%d", err, errByte)
	}
	// And a second one at 0xC001 so the DZRP group shows more than one entry.
	if _, err := c.AddWatchpoint(0xC001, 1, 2); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond) // let the listener's goroutine apply them

	// Open the Watches window and render it.
	hud.ToggleWatches()
	ground := zenui.Colour{R: 200, G: 120, B: 40, A: 0xff}
	rl.BeginDrawing()
	rl.ClearBackground(rl.NewColor(ground.R, ground.G, ground.B, ground.A))
	hud.DrawWatches(w, h)
	rl.DrawRenderBatchActive()
	img := rl.LoadImageFromScreen()
	rl.EndDrawing()

	// Report what the engine holds, so the test log names the synced views.
	groups := hud.cur.e.ViewGroups()
	var names []string
	for _, g := range groups {
		for _, v := range g.Views {
			names = append(names, g.Name+"/"+v.Name)
		}
	}
	t.Logf("views in HUD after client watchpoints: %v", names)
	foundDZRP := false
	for _, g := range groups {
		if g.Name == "Remote Debugger" && len(g.Views) >= 2 {
			foundDZRP = true
		}
	}
	if !foundDZRP {
		t.Errorf("expected a DZRP group with >=2 client watch views, got %v", names)
	}

	if dir := os.Getenv("ZENZX_SHOT_DIR"); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		rl.ExportImage(*img, filepath.Join(dir, "watch_sync_hud.png"))
		t.Logf("wrote %s", filepath.Join(dir, "watch_sync_hud.png"))
	}
	rl.UnloadImage(img)
}

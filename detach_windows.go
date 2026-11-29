// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

//go:build windows

package zenzx

import (
	"os/exec"
	"syscall"
)

// detachCommand makes cmd start in a process group of its own, so a program ZenZX opens for the
// person (VS Code, say) outlives ZenZX and is not stopped with it.
func detachCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}

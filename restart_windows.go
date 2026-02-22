package main

import (
	"os"
	"os/exec"
	"syscall"
)

func restartSelf() {
	exe, err := os.Executable()
	if err != nil {
		return
	}

	cmd := exec.Command(exe)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x00000008, // DETACHED_PROCESS
	}
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil
	_ = cmd.Start()

	os.Exit(0)
}
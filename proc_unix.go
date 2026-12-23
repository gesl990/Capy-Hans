//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func launchApp(appPath string, port int) error {
	arg := fmt.Sprintf("--remote-debugging-port=%d", port)
	var cmd *exec.Cmd
	if strings.HasSuffix(appPath, ".app") {
		cmd = exec.Command("open", "-n", "-a", appPath, "--args", arg)
	} else {
		cmd = exec.Command(appPath, arg)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	return cmd.Start()
}

func quitApp(appPath string) {
	if !processAlive(appPath) {
		return
	}
	exec.Command("osascript", "-e", `tell application id "ai.capy.desktop" to quit`).Run()
	for i := 0; i < 16; i++ {
		if !processAlive(appPath) {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
	exec.Command("pkill", "-f", appPath).Run()
}

func processAlive(appPath string) bool {
	bin := appPath
	if strings.HasSuffix(appPath, ".app") {
		bin = filepath.Join(appPath, "Contents", "MacOS", strings.TrimSuffix(filepath.Base(appPath), ".app"))
	}
	return exec.Command("pgrep", "-f", bin).Run() == nil
}

func makeShortcut() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	home, _ := os.UserHomeDir()
	p := filepath.Join(home, "Desktop", "Capy 中文.command")
	script := fmt.Sprintf("#!/bin/bash\nexec %q\n", exe)
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		return err
	}
	fmt.Println("已生成:", p)
	return nil
}

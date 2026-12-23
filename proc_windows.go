//go:build windows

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
	cmd := exec.Command(appPath, fmt.Sprintf("--remote-debugging-port=%d", port))
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x00000008, // DETACHED_PROCESS
	}
	return cmd.Start()
}

func quitApp(appPath string) {
	name := strings.TrimSuffix(filepath.Base(appPath), ".exe") + ".exe"
	exec.Command("taskkill", "/IM", name).Run()
	for i := 0; i < 12; i++ {
		out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq "+name).Output()
		if err != nil || !strings.Contains(string(out), name) {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
	exec.Command("taskkill", "/IM", name, "/F").Run()
}

func makeShortcut() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	desktop := filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
	p := filepath.Join(desktop, "Capy 中文.bat")
	script := fmt.Sprintf("@echo off\r\nchcp 65001 >nul\r\n\"%s\"\r\npause\r\n", exe)
	if err := os.WriteFile(p, []byte(script), 0o644); err != nil {
		return err
	}
	fmt.Println("已生成:", p)
	return nil
}

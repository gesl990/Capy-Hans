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

func processAlive(appPath string) bool {
	name := strings.TrimSuffix(filepath.Base(appPath), ".exe") + ".exe"
	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq "+name, "/FO", "CSV", "/NH").Output()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(strings.Trim(strings.TrimSpace(line), "\"\r"), name) {
			return true
		}
	}
	return false
}

// terminateProcess 在 Windows 上终止指定 pid（daemon 停止时使用）。
func terminateProcess(pid int) {
	exec.Command("taskkill", "/PID", fmt.Sprint(pid), "/T", "/F").Run()
}

// macOS 独有：Finder 双击时自动在终端重开。Windows 双击 exe 自带控制台，无需处理。
func relaunchInTerminal() bool { return false }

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

/* ---------------- 登录自启守护（启动文件夹） ---------------- */

func startupBatPath() string {
	dir := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Startup")
	return filepath.Join(dir, "capy-hans.bat")
}

func serviceCommand(action string, port int, appFlag string) error {
	p := startupBatPath()
	switch action {
	case "install":
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if exe, err = filepath.Abs(exe); err != nil {
			return err
		}
		args := fmt.Sprintf("-daemon -port %d", port)
		if appFlag != "" {
			args += fmt.Sprintf(" -app \"%s\"", appFlag)
		}
		script := fmt.Sprintf("@echo off\r\nstart \"\" /min \"%s\" %s\r\n", exe, args)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(script), 0o644); err != nil {
			return err
		}
		fmt.Println("已安装登录自启守护：", p)
		fmt.Println("卸载：菜单选 3，或 capy-hans -service uninstall")
		return nil

	case "uninstall":
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		fmt.Println("已卸载登录自启守护。")
		return nil

	case "status":
		if _, err := os.Stat(p); err != nil {
			fmt.Println("未安装登录自启守护。")
			return nil
		}
		fmt.Println("自启文件：", p)
		fmt.Println("运行状态：已安装（登录后自动后台守护）")
		return nil

	default:
		return fmt.Errorf("未知操作 %q（可用 install | status | uninstall）", action)
	}
}

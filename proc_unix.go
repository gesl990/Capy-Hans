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

/* ---------------- 登录自启守护（macOS LaunchAgent） ---------------- */

const launchAgentLabel = "ai.capy.hans"

func launchAgentPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", launchAgentLabel+".plist")
}

func serviceCommand(action string, port int, appFlag string) error {
	p := launchAgentPath()
	switch action {
	case "install":
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if exe, err = filepath.Abs(exe); err != nil {
			return err
		}
		args := []string{exe, "-daemon", "-port", fmt.Sprint(port)}
		if appFlag != "" {
			args = append(args, "-app", appFlag)
		}
		var argXML strings.Builder
		for _, a := range args {
			argXML.WriteString("    <string>" + xmlEscape(a) + "</string>\n")
		}
		home, _ := os.UserHomeDir()
		logPath := filepath.Join(home, "Library", "Logs", "capy-hans.log")
		plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key>
  <array>
%s  </array>
  <key>RunAtLoad</key><true/>
  <key>ProcessType</key><string>Background</string>
  <key>StandardOutPath</key><string>%s</string>
  <key>StandardErrorPath</key><string>%s</string>
</dict>
</plist>
`, launchAgentLabel, argXML.String(), xmlEscape(logPath), xmlEscape(logPath))

		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(plist), 0o644); err != nil {
			return err
		}
		exec.Command("launchctl", "unload", p).Run()
		if out, err := exec.Command("launchctl", "load", "-w", p).CombinedOutput(); err != nil {
			return fmt.Errorf("launchctl load 失败: %v %s", err, strings.TrimSpace(string(out)))
		}
		fmt.Println("已安装登录自启守护：", p)
		fmt.Println("守护日志：", logPath)
		fmt.Println("卸载：菜单选 3，或 capy-hans -service uninstall")
		return nil

	case "uninstall":
		exec.Command("launchctl", "unload", "-w", p).Run()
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
		out, _ := exec.Command("launchctl", "list").Output()
		if strings.Contains(string(out), launchAgentLabel) {
			fmt.Println("运行状态：已加载，守护进程在跑（Capy 启动即汉化）")
		} else {
			fmt.Println("运行状态：已安装但未加载，重启或重新执行安装")
		}
		return nil

	default:
		return fmt.Errorf("未知操作 %q（可用 install | status | uninstall）", action)
	}
}

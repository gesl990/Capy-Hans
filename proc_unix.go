//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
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
	exec.Command("pkill", "-9", "-f", "^"+regexp.QuoteMeta(appBinary(appPath))).Run()
}

func appBinary(appPath string) string {
	if strings.HasSuffix(appPath, ".app") {
		return filepath.Join(appPath, "Contents", "MacOS", strings.TrimSuffix(filepath.Base(appPath), ".app"))
	}
	return appPath
}

// processAlive 用 ps 扫描主进程命令行。之前的 pgrep -f 在 macOS 上匹配不到主进程，
// 会把「正在运行的 Capy」当成没开，从而重复启动第二个实例。
func processAlive(appPath string) bool {
	bin := appBinary(appPath)
	out, err := exec.Command("ps", "-axo", "command=").Output()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == bin || strings.HasPrefix(line, bin+" ") {
			return true
		}
	}
	return false
}

// relaunchInTerminal 在 macOS 上从 Finder 双击启动时（没有 TTY）把程序重新开在终端里，
// 这样用户才能看到交互菜单。优先让 Terminal 打开 app 包里的 run.command，
// 因为 `open -a Terminal <Mach-O 可执行文件>` 并不可靠，会直接退出没有任何界面。
func relaunchInTerminal() bool {
	if runtime.GOOS != "darwin" {
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	launcher := filepath.Join(filepath.Dir(exe), "..", "Resources", "run.command")
	if _, err := os.Stat(launcher); err == nil {
		if err := exec.Command("open", "-a", "Terminal", launcher).Start(); err == nil {
			return true
		}
	}
	script := fmt.Sprintf(`tell application "Terminal"
activate
do script %q
end tell`, "'"+strings.ReplaceAll(exe, "'", `'\''`)+"' -menu")
	return exec.Command("osascript", "-e", script).Run() == nil
}

func terminateProcess(pid int) {
	p, err := os.FindProcess(pid)
	if err != nil {
		return
	}
	p.Signal(syscall.SIGTERM)
}

func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// capyIconPath 找到 Capy.app 的图标文件，用作快捷方式的图标。
func capyIconPath(appPath string) string {
	resDir := filepath.Join(appPath, "Contents", "Resources")
	if data, err := os.ReadFile(filepath.Join(appPath, "Contents", "Info.plist")); err == nil {
		re := regexp.MustCompile(`(?s)<key>CFBundleIconFile</key>\s*<string>([^<]+)</string>`)
		if m := re.FindSubmatch(data); len(m) > 1 {
			name := strings.TrimSpace(string(m[1]))
			if !strings.HasSuffix(name, ".icns") {
				name += ".icns"
			}
			if p := filepath.Join(resDir, name); fileExists(p) {
				return p
			}
		}
	}
	if matches, _ := filepath.Glob(filepath.Join(resDir, "*.icns")); len(matches) > 0 {
		return matches[0]
	}
	return ""
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// makeShortcut 在「应用程序」目录生成包装应用「Capy 中文.app」，
// 双击后由 launcher 脚本在后台以 -nogui 模式启动 Capy 并注入汉化。
func makeShortcut(port int) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.Abs(exe); err != nil {
		return err
	}
	appsDir := "/Applications"
	if probe, err := os.CreateTemp(appsDir, ".capy-hans-write-*"); err != nil {
		home, _ := os.UserHomeDir()
		appsDir = filepath.Join(home, "Applications")
	} else {
		probe.Close()
		os.Remove(probe.Name())
	}

	appPath := filepath.Join(appsDir, "Capy 中文.app")
	contentsDir := filepath.Join(appPath, "Contents")
	macosDir := filepath.Join(contentsDir, "MacOS")
	resourcesDir := filepath.Join(contentsDir, "Resources")
	if err := os.MkdirAll(macosDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(resourcesDir, 0o755); err != nil {
		return err
	}

	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key>
	<string>launcher</string>
	<key>CFBundleIconFile</key>
	<string>icon.icns</string>
	<key>CFBundleIdentifier</key>
	<string>ai.capy.hans.wrapper</string>
	<key>CFBundleName</key>
	<string>Capy 中文</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>LSUIElement</key>
	<true/>
</dict>
</plist>
`
	if err := os.WriteFile(filepath.Join(contentsDir, "Info.plist"), []byte(plist), 0o644); err != nil {
		return err
	}

	launcher := fmt.Sprintf(`#!/bin/bash
# 由 Capy-Hans 生成：无界面启动汉化会话，日志写入 ~/Library/Logs/capy-hans.log
LOG_DIR="$HOME/Library/Logs"
LOG_FILE="$LOG_DIR/capy-hans.log"
mkdir -p "$LOG_DIR"
nohup %s -nogui -port %d >> "$LOG_FILE" 2>&1 &
`, shQuote(exe), port)
	launcherPath := filepath.Join(macosDir, "launcher")
	if err := os.WriteFile(launcherPath, []byte(launcher), 0o755); err != nil {
		return err
	}

	if appPathDetected := findApp(); appPathDetected != "" {
		if icon := capyIconPath(appPathDetected); icon != "" {
			if data, err := os.ReadFile(icon); err == nil {
				if err := os.WriteFile(filepath.Join(resourcesDir, "icon.icns"), data, 0o644); err != nil {
					fmt.Println("[提示] 图标复制失败:", err)
				}
			}
		}
	}

	fmt.Println("已生成快捷方式:", appPath)
	fmt.Println("双击即可打开已汉化的 Capy；日志：~/Library/Logs/capy-hans.log")
	return nil
}

// activateApp 把已经运行并开启调试端口的 Capy 窗口带到前台。
func activateApp(appPath string) {
	if strings.HasSuffix(appPath, ".app") {
		exec.Command("open", "-a", appPath).Run()
		return
	}
	exec.Command(appPath).Start()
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

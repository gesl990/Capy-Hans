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
	"unsafe"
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

// findHeadlessConhost 返回可用于无窗口启动的 conhost.exe 路径（Win10 1809+）。
func findHeadlessConhost() string {
	nt := syscall.NewLazyDLL("ntdll.dll")
	proc := nt.NewProc("RtlGetNtVersionNumbers")
	var major, minor, build uint32
	proc.Call(uintptr(unsafe.Pointer(&major)), uintptr(unsafe.Pointer(&minor)), uintptr(unsafe.Pointer(&build)))
	build &= 0xffff
	if major < 10 || (major == 10 && build < 17763) {
		return ""
	}
	sysDir := os.Getenv("SystemRoot")
	if sysDir == "" {
		sysDir = `C:\Windows`
	}
	p := filepath.Join(sysDir, "System32", "conhost.exe")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return ""
}

// makeShortcut 在桌面生成「Capy 中文.lnk」，双击后无窗口运行 `capy-hans -nogui`，
// 由它拉起 Capy 并注入汉化。图标沿用 Capy 自己的 exe 图标。
func makeShortcut(port int) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.Abs(exe); err != nil {
		return err
	}
	desktop := filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
	lnkPath := filepath.Join(desktop, "Capy 中文.lnk")

	target := exe
	args := fmt.Sprintf("-nogui -port %d", port)
	if conhost := findHeadlessConhost(); conhost != "" {
		target = conhost
		args = fmt.Sprintf(`--headless "%s" -nogui -port %d`, exe, port)
	}
	icon := findApp()

	const ps = `
$sh = New-Object -ComObject WScript.Shell
$l = $sh.CreateShortcut($env:CAPY_HANS_LNK)
$l.TargetPath = $env:CAPY_HANS_TARGET
$l.Arguments = $env:CAPY_HANS_ARGS
$l.WorkingDirectory = $env:CAPY_HANS_CWD
if ($env:CAPY_HANS_ICON) { $l.IconLocation = $env:CAPY_HANS_ICON + ',0' }
$l.Description = '打开已汉化的 Capy'
$l.Save()
`
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", ps)
	cmd.Env = append(os.Environ(),
		"CAPY_HANS_LNK="+lnkPath,
		"CAPY_HANS_TARGET="+target,
		"CAPY_HANS_ARGS="+args,
		"CAPY_HANS_CWD="+filepath.Dir(exe),
		"CAPY_HANS_ICON="+icon,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("PowerShell 快捷方式生成失败: %v %s", err, strings.TrimSpace(string(out)))
	}
	fmt.Println("已生成快捷方式:", lnkPath)
	fmt.Println("双击即可打开已汉化的 Capy。")
	return nil
}

// activateApp 在 Windows 上把已运行的 Capy 窗口带到前台。
func activateApp(appPath string) {
	name := strings.TrimSuffix(filepath.Base(appPath), ".exe")
	ps := fmt.Sprintf(`$w = Get-Process -Name %q -ErrorAction SilentlyContinue | Select-Object -First 1; if ($w) { $sh = New-Object -ComObject WScript.Shell; $sh.AppActivate($w.Id) | Out-Null }`, name)
	exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", ps).Run()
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

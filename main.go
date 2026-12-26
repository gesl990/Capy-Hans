// Capy-Hans —— Capy 桌面端简体中文实时汉化（CDP 注入，零改包）
//
// 用法:
//
//	capy-hans                无参数运行：中文交互菜单（启动汉化 / 开机自启 / 快捷方式）
//	capy-hans -app <路径>     指定 Capy 可执行文件/应用包路径
//	capy-hans -port 9333     调试端口
//	capy-hans -dict <文件>    额外词表(JSON)，与内置词表合并
//	capy-hans -once          只注入一次，不常驻
//	capy-hans -shortcut      生成「Capy 中文」快捷方式（macOS 为应用程序目录里的包装 app，Windows 为桌面 .lnk）
//	capy-hans -nogui         无界面一次性汉化：启动 Capy、注入后退出，供快捷方式调用
//	capy-hans -daemon        后台守护模式（常驻、无菜单，适合登录自启）
//	capy-hans -stop          停止守护并恢复英文界面
//	capy-hans -service <动作> 登录自启守护：install | status | uninstall
//	capy-hans -version       版本
package main

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"
)

const version = "1.6.0"

//go:embed assets/translate.js
var translateJS string

//go:embed assets/dict-*.json
var dictFS embed.FS

type target struct {
	Type                 string `json:"type"`
	Title                string `json:"title"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

var sigCh = make(chan os.Signal, 1)

func sigReceived() bool {
	select {
	case <-sigCh:
		return true
	default:
		return false
	}
}

func main() {
	var (
		appFlag  = flag.String("app", "", "Capy 应用路径（默认自动查找）")
		port     = flag.Int("port", 9333, "CDP 调试端口")
		dictPath = flag.String("dict", "", "自定义词表 JSON（与内置词表合并）")
		once     = flag.Bool("once", false, "只注入一次后退出")
		shortcut = flag.Bool("shortcut", false, "生成「Capy 中文」快捷方式")
		service  = flag.String("service", "", "登录自启守护：install | status | uninstall")
		daemon   = flag.Bool("daemon", false, "后台守护模式（常驻、无菜单）")
		stop     = flag.Bool("stop", false, "停止守护并恢复英文界面")
		menu     = flag.Bool("menu", false, "直接打开交互菜单")
		nogui    = flag.Bool("nogui", false, "无界面一次性汉化（供快捷方式调用）")
		ver      = flag.Bool("version", false, "显示版本")
	)
	flag.Parse()

	if *ver {
		fmt.Printf("capy-hans %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
		return
	}

	if *stop {
		if err := stopCommand(*port); err != nil {
			fmt.Println("停止失败:", err)
			os.Exit(1)
		}
		return
	}

	if *service != "" {
		if err := serviceCommand(*service, *port, *appFlag); err != nil {
			fmt.Println("服务操作失败:", err)
			os.Exit(1)
		}
		return
	}

	if *shortcut {
		if err := makeShortcut(*port); err != nil {
			fmt.Println("创建快捷方式失败:", err)
			os.Exit(1)
		}
		return
	}

	if *nogui {
		if err := runSession(*port, *appFlag, *dictPath); err != nil {
			fmt.Println("启动失败:", err)
			os.Exit(1)
		}
		return
	}

	if *daemon {
		runDaemon(*port, *appFlag, *dictPath)
		return
	}

	if *menu {
		interactiveMenu(*port)
		return
	}

	// 从 Finder 双击 Capy-Hans.app 或裸二进制时没有终端，自动在终端里重开自己
	if flag.NFlag() == 0 && !isTTY() && relaunchInTerminal() {
		return
	}

	// 不带任何参数、且在终端里运行（双击启动器就是这种情况）→ 给交互菜单
	if flag.NFlag() == 0 && isTTY() {
		interactiveMenu(*port)
		return
	}

	if *once {
		if err := localizeOnce(*port, *appFlag, *dictPath, false); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		return
	}
	if err := runInject(*port, *appFlag, *dictPath, false); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// interactiveMenu 无参数运行时的中文菜单，照着参考项目的体验来
func interactiveMenu(port int) {
	fmt.Printf("\nCapy-Hans %s — Capy 桌面端简体中文汉化（零改包 · CDP 注入）\n", version)
	fmt.Printf("平台：%s/%s    调试端口：%d\n", runtime.GOOS, runtime.GOARCH, port)
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(`
请选择操作（输入数字后回车）：
  1) 启动汉化          立即汉化并退出，不占后台
  2) 安装登录自启      后台守护，之后点 Capy 图标也自动汉化
  3) 卸载登录自启      停止守护并删除自启项
  4) 创建中文启动图标  双击即用汉化的 Capy（macOS 进「应用程序」，Windows 进桌面）
  5) 查看守护状态
  6) 版本信息
  7) 恢复英文          停止守护并还原当前界面
  0) 退出
> `)
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		switch strings.TrimSpace(line) {
		case "1":
			if err := localizeOnce(port, "", "", false); err != nil {
				fmt.Println(err)
			}
			return
		case "2":
			if err := serviceCommand("install", port, ""); err != nil {
				fmt.Println("安装失败:", err)
			}
		case "3":
			if err := serviceCommand("uninstall", port, ""); err != nil {
				fmt.Println("卸载失败:", err)
			}
		case "4":
			if err := makeShortcut(port); err != nil {
				fmt.Println("创建失败:", err)
			}
		case "5":
			if err := serviceCommand("status", port, ""); err != nil {
				fmt.Println(err)
			}
		case "6":
			fmt.Printf("capy-hans %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
		case "7":
			if err := stopCommand(port); err != nil {
				fmt.Println("还原失败:", err)
			}
		case "0", "q", "Q", "exit":
			return
		default:
			fmt.Println("无效选项，请输入 0-7。")
		}
	}
}

// runDaemon 后台守护：不读键盘，Capy 一启动就接管，退出后自动等待下一次
func runDaemon(port int, appFlag, dictPath string) {
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	writePid()
	defer removePid()
	fmt.Printf("[%s] 守护模式启动（端口 %d）\n", time.Now().Format("2006-01-02 15:04:05"), port)
	for {
		if sigReceived() {
			return
		}
		if err := runInject(port, appFlag, dictPath, false); err != nil {
			fmt.Printf("[%s] %v；3 秒后重试\n", time.Now().Format("15:04:05"), err)
			time.Sleep(3 * time.Second)
		}
		if sigReceived() {
			return
		}
	}
}

// runInject 启动/接管 Capy 并持续注入；端口掉了会自动重新拉起
func runInject(port int, appFlag, dictPath string, once bool) error {
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	dict, payload, ver6, err := buildPayload(dictPath)
	if err != nil {
		return err
	}

	appPath := appFlag
	if appPath == "" {
		appPath = findApp()
	}
	if appPath == "" {
		return errors.New("没找到 Capy，请用 -app 指定路径")
	}

	ensureRunning := func() error {
		if portAlive(port) {
			return nil
		}
		if processAlive(appPath) {
			fmt.Println("Capy 正在运行但没开调试端口，先退出再用调试模式启动…")
			quitApp(appPath)
		}
		fmt.Printf("启动 Capy：%s（调试端口 %d）\n", appPath, port)
		if err := launchApp(appPath, port); err != nil {
			return fmt.Errorf("启动失败: %w", err)
		}
		if !waitPort(port, 30*time.Second) {
			return errors.New("等待调试端口超时；若 Capy 已在运行，请先完全退出它再试")
		}
		return nil
	}

	if err := ensureRunning(); err != nil {
		return err
	}

	fmt.Printf("词表 %d 条，开始注入（Ctrl+C 结束并恢复英文）\n", len(dict))
	injected := 0
	for {
		if sigReceived() {
			if n, err := restoreAll(port); err == nil {
				fmt.Printf("已退出汉化，%d 个页面已恢复英文\n", n)
			}
			return nil
		}
		if !portAlive(port) {
			if once {
				return errors.New("调试端口已关闭")
			}
			time.Sleep(2 * time.Second)
			if err := ensureRunning(); err != nil {
				fmt.Println(err)
				time.Sleep(3 * time.Second)
				continue
			}
		}
		n, err := tick(port, payload, ver6)
		if err != nil {
			// 页面切换/加载中会短暂失败，忽略
		}
		injected += n
		if once {
			if injected == 0 {
				fmt.Println("没有可注入的页面（Capy 主窗口可能还没准备好）。")
			}
			return nil
		}
		time.Sleep(1500 * time.Millisecond)
	}
}

// localizeOnce 一次性汉化：确保 Capy 以调试端口运行，等界面出现后注入脚本并退出。
// 注入脚本自带 MutationObserver 与定时补扫，进程退出后仍继续翻译后续路由和插件文案。
func localizeOnce(port int, appFlag, dictPath string, activate bool) error {
	dict, payload, ver6, err := buildPayload(dictPath)
	if err != nil {
		return err
	}
	appPath := appFlag
	if appPath == "" {
		appPath = findApp()
	}
	if appPath == "" {
		return errors.New("没找到 Capy，请用 -app 指定路径")
	}
	if !portAlive(port) {
		if processAlive(appPath) {
			fmt.Println("Capy 正在运行但没开调试端口，先退出再以调试模式启动…")
			quitApp(appPath)
		}
		if err := launchApp(appPath, port); err != nil {
			return fmt.Errorf("启动失败: %w", err)
		}
		if !waitPort(port, 30*time.Second) {
			return errors.New("等待调试端口超时；若 Capy 已在运行，请先完全退出它再试")
		}
	}
	if !waitCapyPage(port, 25*time.Second) {
		return errors.New("等待 Capy 界面加载超时")
	}
	fmt.Printf("词表 %d 条，正在注入汉化…\n", len(dict))
	tick(port, payload, ver6)
	time.Sleep(1500 * time.Millisecond)
	tick(port, payload, ver6)
	if activate {
		activateApp(appPath)
	}
	fmt.Println("汉化完成，本次汉化进程已退出")
	return nil
}

// runSession 快捷方式调用的无界面入口：一次性汉化后退出。
func runSession(port int, appFlag, dictPath string) error {
	return localizeOnce(port, appFlag, dictPath, true)
}

// stopCommand 停止后台守护并把当前页面还原成英文
func stopCommand(port int) error {
	if pid := readPid(); pid > 0 {
		terminateProcess(pid)
		removePid()
		time.Sleep(300 * time.Millisecond)
		fmt.Println("已停止后台守护。")
	}
	n, err := restoreAll(port)
	if err != nil {
		fmt.Println("当前没有正在运行的汉化会话。")
		return nil
	}
	fmt.Printf("已恢复 %d 个页面的英文界面。\n", n)
	return nil
}

func restoreAll(port int) (int, error) {
	ts, err := listTargets(port)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, t := range ts {
		if !isCapyPage(t) {
			continue
		}
		v, err := wsEval(t.WebSocketDebuggerURL, `(window.__capyZhRestore ? window.__capyZhRestore() : 'none')`)
		if err != nil {
			continue
		}
		if s, ok := v.(string); ok && s == "restored" {
			n++
		}
	}
	return n, nil
}

/* ---------------- 词表与注入负载 ---------------- */

// embeddedDict 把 assets/dict-*.json 分片按文件名顺序合并，分片直接嵌入二进制，
// 这样全新 clone 后直接 go build 也能成功，不依赖额外的合并脚本。
func embeddedDict() (map[string]string, error) {
	files, err := fs.Glob(dictFS, "assets/dict-*.json")
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	dict := map[string]string{}
	for _, name := range files {
		b, err := dictFS.ReadFile(name)
		if err != nil {
			return nil, err
		}
		part := map[string]string{}
		if err := json.Unmarshal(b, &part); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for k, v := range part {
			dict[k] = v
		}
	}
	return dict, nil
}

// buildPayload 合并词表并生成注入用脚本
func buildPayload(dictPath string) (map[string]string, string, string, error) {
	dict, err := loadDict(dictPath)
	if err != nil {
		return nil, "", "", fmt.Errorf("词表加载失败: %w", err)
	}
	hash := sha1.Sum([]byte(mustJSON(dict) + translateJS))
	ver6 := fmt.Sprintf("%x", hash)[:10]
	payload := fmt.Sprintf("window.__CAPY_ZH_DICT = %s;\nwindow.__CAPY_ZH_VER = %q;\n%s",
		mustJSON(dict), ver6, translateJS)
	return dict, payload, ver6, nil
}

// xmlEscape 用于生成 LaunchAgent 的 plist
func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func loadDict(extra string) (map[string]string, error) {
	dict, err := embeddedDict()
	if err != nil {
		return nil, err
	}
	if extra == "" {
		// 同目录下的 dict.json 自动叠加，方便用户不改内置词表
		if exe, err := os.Executable(); err == nil {
			p := filepath.Join(filepath.Dir(exe), "dict.json")
			if _, err := os.Stat(p); err == nil {
				extra = p
			}
		}
	}
	if extra != "" {
		b, err := os.ReadFile(extra)
		if err != nil {
			return nil, err
		}
		add := map[string]string{}
		if err := json.Unmarshal(b, &add); err != nil {
			return nil, fmt.Errorf("%s: %w", extra, err)
		}
		for k, v := range add {
			dict[k] = v
		}
	}
	return dict, nil
}

func findApp() string {
	if runtime.GOOS == "darwin" {
		cands := []string{"/Applications/Capy.app", filepath.Join(os.Getenv("HOME"), "Applications", "Capy.app")}
		for _, c := range cands {
			if _, err := os.Stat(c); err == nil {
				return c
			}
		}
		return ""
	}
	// Windows
	var roots []string
	for _, k := range []string{"LOCALAPPDATA", "PROGRAMFILES", "PROGRAMFILES(X86)"} {
		if v := os.Getenv(k); v != "" {
			roots = append(roots, v)
		}
	}
	rels := []string{
		`Capy\Capy.exe`,
		`Capy\current\Capy.exe`,
		`Programs\Capy\Capy.exe`,
		`Programs\capy-desktop\Capy.exe`,
	}
	for _, r := range roots {
		for _, rel := range rels {
			p := filepath.Join(r, rel)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
		matches, _ := filepath.Glob(filepath.Join(r, `Capy\app-*\Capy.exe`))
		if len(matches) > 0 {
			return matches[len(matches)-1]
		}
	}
	return ""
}

func portAlive(port int) bool {
	c := http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/json/version", port))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	return resp.StatusCode == 200
}

func waitPort(port int, d time.Duration) bool {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if portAlive(port) {
			return true
		}
		time.Sleep(500 * time.Millisecond)
	}
	return false
}

func listTargets(port int) ([]target, error) {
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/json/list", port))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var ts []target
	if err := json.NewDecoder(resp.Body).Decode(&ts); err != nil {
		return nil, err
	}
	return ts, nil
}

// isCapyPage 只接管 Capy 自身的页面，避免误注入到外部网页或开发者工具
func isCapyPage(t target) bool {
	return t.Type == "page" && t.WebSocketDebuggerURL != "" && strings.HasPrefix(t.URL, "capy://")
}

// waitCapyPage 等待 Capy 主窗口的调试页面出现（应用启动时页面会比端口晚一点就绪）。
func waitCapyPage(port int, d time.Duration) bool {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if ts, err := listTargets(port); err == nil {
			for _, t := range ts {
				if isCapyPage(t) {
					return true
				}
			}
		}
		time.Sleep(400 * time.Millisecond)
	}
	return false
}

func tick(port int, payload, ver string) (int, error) {
	ts, err := listTargets(port)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, t := range ts {
		if !isCapyPage(t) {
			continue
		}
		probe := fmt.Sprintf(`(window.__capyZhInstalled && window.__capyZhInstalled.ver === %q) ? 1 : 0`, ver)
		v, err := wsEval(t.WebSocketDebuggerURL, probe)
		if err == nil {
			if f, ok := v.(float64); ok && f == 1 {
				continue
			}
		}
		if _, err := wsEval(t.WebSocketDebuggerURL, payload); err == nil {
			n++
			fmt.Printf("[%s] 注入成功 → %s\n", time.Now().Format("15:04:05"), strings.TrimSpace(t.Title))
		}
	}
	return n, nil
}

/* ---------------- 守护进程 pid 文件 ---------------- */

func pidFilePath() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "capy-hans.pid")
}

func writePid() {
	if err := os.WriteFile(pidFilePath(), []byte(fmt.Sprint(os.Getpid())), 0o644); err != nil {
		fmt.Println("写入 pid 文件失败:", err)
	}
}

func removePid() {
	os.Remove(pidFilePath())
}

func readPid() int {
	b, err := os.ReadFile(pidFilePath())
	if err != nil {
		return 0
	}
	pid := 0
	fmt.Sscanf(strings.TrimSpace(string(b)), "%d", &pid)
	if pid <= 0 || pid == os.Getpid() {
		return 0
	}
	return pid
}

/* ---------------- 极简 WebSocket 客户端（仅用于 CDP，无第三方依赖） ---------------- */

func wsEval(wsURL, expression string) (any, error) {
	u, err := url.Parse(wsURL)
	if err != nil {
		return nil, err
	}
	conn, err := net.DialTimeout("tcp", u.Host, 5*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(8 * time.Second))

	key := make([]byte, 16)
	rand.Read(key)
	req := fmt.Sprintf("GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		u.RequestURI(), u.Host, base64.StdEncoding.EncodeToString(key))
	if _, err := conn.Write([]byte(req)); err != nil {
		return nil, err
	}
	br := bufio.NewReader(conn)
	status, err := br.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if !strings.Contains(status, "101") {
		return nil, fmt.Errorf("握手失败: %s", strings.TrimSpace(status))
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		if line == "\r\n" {
			break
		}
	}

	msg := map[string]any{
		"id":     1,
		"method": "Runtime.evaluate",
		"params": map[string]any{"expression": expression, "returnByValue": true, "awaitPromise": true},
	}
	body, _ := json.Marshal(msg)
	if err := writeFrame(conn, 1, body); err != nil {
		return nil, err
	}

	for {
		op, data, err := readFrame(br)
		if err != nil {
			return nil, err
		}
		switch op {
		case 8: // close
			return nil, errors.New("连接被关闭")
		case 9: // ping
			writeFrame(conn, 10, data)
			continue
		case 1, 2:
			var resp struct {
				ID     int             `json:"id"`
				Result json.RawMessage `json:"result"`
				Error  json.RawMessage `json:"error"`
			}
			if err := json.Unmarshal(data, &resp); err != nil {
				return nil, err
			}
			if len(resp.Error) > 0 && string(resp.Error) != "null" {
				return nil, fmt.Errorf("CDP 错误: %s", string(resp.Error))
			}
			if resp.ID == 1 {
				var r struct {
					Result struct {
						Value any `json:"value"`
					} `json:"result"`
				}
				if err := json.Unmarshal(resp.Result, &r); err != nil {
					return nil, err
				}
				return r.Result.Value, nil
			}
		}
	}
}

func writeFrame(w io.Writer, opcode byte, payload []byte) error {
	var hdr []byte
	hdr = append(hdr, 0x80|opcode)
	l := len(payload)
	switch {
	case l < 126:
		hdr = append(hdr, 0x80|byte(l))
	case l < 65536:
		hdr = append(hdr, 0x80|126, 0, 0)
		binary.BigEndian.PutUint16(hdr[len(hdr)-2:], uint16(l))
	default:
		hdr = append(hdr, 0x80|127, 0, 0, 0, 0, 0, 0, 0, 0)
		binary.BigEndian.PutUint64(hdr[len(hdr)-8:], uint64(l))
	}
	mask := make([]byte, 4)
	rand.Read(mask)
	hdr = append(hdr, mask...)
	masked := make([]byte, l)
	for i := 0; i < l; i++ {
		masked[i] = payload[i] ^ mask[i%4]
	}
	if _, err := w.Write(hdr); err != nil {
		return err
	}
	_, err := w.Write(masked)
	return err
}

func readFrame(r *bufio.Reader) (byte, []byte, error) {
	var head [2]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return 0, nil, err
	}
	opcode := head[0] & 0x0f
	masked := head[1]&0x80 != 0
	l := int(head[1] & 0x7f)
	switch l {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		l = int(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		l = int(binary.BigEndian.Uint64(ext[:]))
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(r, mask[:]); err != nil {
			return 0, nil, err
		}
	}
	buf := make([]byte, l)
	if _, err := io.ReadFull(r, buf); err != nil {
		return 0, nil, err
	}
	if masked {
		for i := range buf {
			buf[i] ^= mask[i%4]
		}
	}
	return opcode, buf, nil
}

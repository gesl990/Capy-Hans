// Capy-Hans —— Capy 桌面端简体中文实时汉化（CDP 注入，零改包）
//
// 用法:
//
//	capy-hans                启动 Capy 并持续注入中文（Ctrl+C 结束）
//	capy-hans -app <路径>     指定 Capy 可执行文件/应用包路径
//	capy-hans -port 9333     调试端口
//	capy-hans -dict <文件>    额外词表(JSON)，与内置词表合并
//	capy-hans -once          只注入一次，不常驻
//	capy-hans -shortcut      在桌面生成一键启动脚本
//	capy-hans -version       版本
package main

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const version = "1.0.0"

//go:embed assets/translate.js
var translateJS string

//go:embed assets/dict.json
var embeddedDict []byte

type target struct {
	Type                 string `json:"type"`
	Title                string `json:"title"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

func main() {
	var (
		appFlag  = flag.String("app", "", "Capy 应用路径（默认自动查找）")
		port     = flag.Int("port", 9333, "CDP 调试端口")
		dictPath = flag.String("dict", "", "自定义词表 JSON（与内置词表合并）")
		once     = flag.Bool("once", false, "只注入一次后退出")
		shortcut = flag.Bool("shortcut", false, "在桌面生成一键启动脚本")
		ver      = flag.Bool("version", false, "显示版本")
	)
	flag.Parse()

	if *ver {
		fmt.Printf("capy-hans %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
		return
	}

	if *shortcut {
		if err := makeShortcut(); err != nil {
			fmt.Println("创建快捷方式失败:", err)
			os.Exit(1)
		}
		return
	}

	dict, err := loadDict(*dictPath)
	if err != nil {
		fmt.Println("词表加载失败:", err)
		os.Exit(1)
	}
	hash := sha1.Sum([]byte(mustJSON(dict) + translateJS))
	ver6 := fmt.Sprintf("%x", hash)[:10]
	payload := fmt.Sprintf("window.__CAPY_ZH_DICT = %s;\nwindow.__CAPY_ZH_VER = %q;\n%s",
		mustJSON(dict), ver6, translateJS)

	appPath := *appFlag
	if appPath == "" {
		appPath = findApp()
	}
	if appPath == "" {
		fmt.Println("没找到 Capy，请用 -app 指定路径。")
		os.Exit(1)
	}

	if !portAlive(*port) {
		quitApp(appPath)
		fmt.Printf("启动 Capy：%s（调试端口 %d）\n", appPath, *port)
		if err := launchApp(appPath, *port); err != nil {
			fmt.Println("启动失败:", err)
			os.Exit(1)
		}
		if !waitPort(*port, 30*time.Second) {
			fmt.Println("等待调试端口超时。若 Capy 已在运行，请先完全退出它再试。")
			os.Exit(1)
		}
	} else {
		fmt.Printf("调试端口 %d 已就绪，直接注入。\n", *port)
	}

	fmt.Printf("词表 %d 条，开始注入（Ctrl+C 结束）\n", len(dict))
	injected := 0
	for {
		n, err := tick(*port, payload, ver6)
		if err != nil {
			// 页面切换/加载中会短暂失败，忽略
		}
		injected += n
		if *once {
			if injected == 0 {
				fmt.Println("没有可注入的页面（Capy 主窗口可能还没准备好）。")
			}
			return
		}
		time.Sleep(1500 * time.Millisecond)
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func loadDict(extra string) (map[string]string, error) {
	dict := map[string]string{}
	if err := json.Unmarshal(embeddedDict, &dict); err != nil {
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
		`Capy\Capy.exe`,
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

func tick(port int, payload, ver string) (int, error) {
	ts, err := listTargets(port)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, t := range ts {
		if t.Type != "page" || t.WebSocketDebuggerURL == "" {
			continue
		}
		if !strings.HasPrefix(t.URL, "capy://") && !strings.Contains(t.URL, "capy") {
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

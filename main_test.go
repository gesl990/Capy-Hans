package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddedDict(t *testing.T) {
	dict, err := embeddedDict()
	if err != nil {
		t.Fatalf("embeddedDict: %v", err)
	}
	if len(dict) != 4123 {
		t.Fatalf("期望 4123 条内置词条，实际 %d 条", len(dict))
	}
	for k, v := range dict {
		if strings.TrimSpace(k) == "" || strings.TrimSpace(v) == "" {
			t.Fatalf("存在空词条: %q -> %q", k, v)
		}
	}
	if dict["New thread"] != "新对话" {
		t.Fatalf("词表内容异常: %q", dict["New thread"])
	}
}

func TestLoadDictOverride(t *testing.T) {
	p := filepath.Join(t.TempDir(), "dict.json")
	if err := os.WriteFile(p, []byte(`{"New thread":"我的对话","My Custom":"自定义"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	dict, err := loadDict(p)
	if err != nil {
		t.Fatalf("loadDict: %v", err)
	}
	if dict["New thread"] != "我的对话" {
		t.Fatalf("外部词表未覆盖内置词条: %q", dict["New thread"])
	}
	if dict["My Custom"] != "自定义" || len(dict) != 4124 {
		t.Fatalf("外部词条未合并: %q, 共 %d 条", dict["My Custom"], len(dict))
	}
}

func TestLoadDictBadFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "dict.json")
	if err := os.WriteFile(p, []byte(`{bad json`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadDict(p); err == nil {
		t.Fatal("非法 JSON 应该返回错误")
	}
}

func TestBuildPayloadDeterministic(t *testing.T) {
	dict, payload, ver, err := buildPayload("")
	if err != nil {
		t.Fatalf("buildPayload: %v", err)
	}
	if len(dict) == 0 || ver == "" || !strings.Contains(payload, translateJS) {
		t.Fatal("注入负载不完整")
	}
	_, _, ver2, _ := buildPayload("")
	if ver != ver2 {
		t.Fatal("同一词表应生成稳定的版本指纹")
	}
}

func TestIsCapyPage(t *testing.T) {
	cases := []struct {
		name string
		t    target
		want bool
	}{
		{"主窗口", target{Type: "page", URL: "capy://app/", WebSocketDebuggerURL: "ws://x"}, true},
		{"外部网页包含 capy 字样", target{Type: "page", URL: "https://github.com/Scrapybara/capy", WebSocketDebuggerURL: "ws://x"}, false},
		{"非 page target", target{Type: "service_worker", URL: "capy://app/", WebSocketDebuggerURL: "ws://x"}, false},
		{"缺少调试地址", target{Type: "page", URL: "capy://app/"}, false},
	}
	for _, c := range cases {
		if got := isCapyPage(c.t); got != c.want {
			t.Errorf("%s: isCapyPage = %v, 期望 %v", c.name, got, c.want)
		}
	}
}

func TestXMLEscape(t *testing.T) {
	in := `/Applications/My App & <Capy>.app`
	got := xmlEscape(in)
	if strings.ContainsAny(got, "<>") || strings.Contains(got, "& ") || !strings.Contains(got, "&amp;") || !strings.Contains(got, "&lt;") {
		t.Fatalf("xmlEscape 输出异常: %q", got)
	}
}

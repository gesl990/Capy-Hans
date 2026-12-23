<div align="center">

# Capy 汉化工具 (Capy-Hans)

专为 **Capy 桌面端**（macOS / Windows）做的**零改包**简体中文汉化工具

单文件开箱即用 · 无需 Node.js / Python · 不破坏官方签名与公证 · 词表 1372 条

[![Release](https://img.shields.io/github/v/release/gesl990/Capy-Hans?label=Release&color=blue)](https://github.com/gesl990/Capy-Hans/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/gesl990/Capy-Hans/total?label=Downloads&color=brightgreen)](https://github.com/gesl990/Capy-Hans/releases)
[![Stars](https://img.shields.io/github/stars/gesl990/Capy-Hans?color=f59e0b)](https://github.com/gesl990/Capy-Hans/stargazers)
[![CI](https://github.com/gesl990/Capy-Hans/actions/workflows/release.yml/badge.svg)](https://github.com/gesl990/Capy-Hans/actions/workflows/release.yml)
[![Platform](https://img.shields.io/badge/Platform-macOS%20%7C%20Windows-555555)](#下载)

**适配版本**　**Capy `0.13.2`**（Electron 45）

[效果预览](#效果预览) · [下载](#下载) · [快速使用](#快速使用) · [命令行参数](#命令行参数) · [自定义词表](#自定义词表) · [常见问题](#常见问题)

</div>

技术路线与 [Antigravity-Hans](https://github.com/yuexps/Antigravity-Hans) 一致：通过 Chrome 调试协议（CDP）把翻译脚本注入界面，实时替换文案。

- **不改包**：`Capy.app` / `Capy.exe` 一个字节都不动，`ElectronAsarIntegrity` 与代码签名保持原样
- **单文件**：Go 编写，纯标准库，无运行时依赖，下载即用
- **升级基本免维护**：官方更新后重新跑一次即可，词表未覆盖的新文案补词表就行
- **正文隔离**：只翻界面文本，输入框、代码块、AI 回复正文一律跳过

已实测：**macOS（Capy 0.13.2，Intel / Apple Silicon 通用构建）**。Windows 版按同一协议实现并由 CI 自动构建，尚未在真机回归，欢迎提 Issue。

## 效果预览

新对话页：

![新对话页汉化效果](docs/images/preview-home.png)

设置 · 常规：

![设置常规页汉化效果](docs/images/preview-settings-general.png)

设置 · 快捷键（含「跳到侧边栏第 1-9 个对话」这类运行时拼出来的文案）：

![设置快捷键页汉化效果](docs/images/preview-settings-shortcuts.png)

设置 · 通知与模型：

![设置通知页汉化效果](docs/images/preview-settings-notifications.png)

![设置模型页汉化效果](docs/images/preview-settings-models.png)

云盘：

![云盘页汉化效果](docs/images/preview-cloud.png)

<details>
<summary>汉化前的原始英文界面（对照用）</summary>

![汉化前](docs/images/preview-before.png)

</details>

## 下载

前往 [Releases](https://github.com/gesl990/Capy-Hans/releases/latest) 下载对应平台单文件：

| 平台 | 文件 |
| --- | --- |
| macOS Apple Silicon | `capy-hans-macos-arm64` |
| macOS Intel | `capy-hans-macos-amd64` |
| Windows x64 | `capy-hans-windows-amd64.exe` |
| Windows ARM64 | `capy-hans-windows-arm64.exe` |

每次发布同时附 `dict.json`（可编辑词表）与 `SHA256SUMS`（校验用，`shasum -a 256 -c SHA256SUMS`）。

没看到包？到 Actions → release → **Run workflow** 手动跑一次，完成后会生成 `latest` 发布页。

## 快速使用

### macOS

```bash
chmod +x capy-hans-macos-arm64        # Intel 机器换成 amd64
xattr -d com.apple.quarantine capy-hans-macos-arm64   # 首次运行若被拦，去掉下载隔离属性
./capy-hans-macos-arm64
```

### Windows

```powershell
capy-hans-windows-amd64.exe
```

首次运行会自动：退出正在运行的 Capy → 带 `--remote-debugging-port=9333` 重新启动 → 持续注入中文。
想回英文：`Ctrl+C` 结束工具，再正常打开 Capy 即可（原包从未被改）。

生成桌面一键启动图标（macOS 为 `.command`，Windows 为 `.bat`）：

```bash
capy-hans -shortcut
```

## 命令行参数

| 参数 | 说明 |
| --- | --- |
| `-app <路径>` | 指定 Capy 路径，默认自动查找（macOS `/Applications/Capy.app`；Windows `%LOCALAPPDATA%\Capy\Capy.exe` 等） |
| `-port <端口>` | 调试端口，默认 `9333` |
| `-dict <文件>` | 追加词表（JSON），与内置词表合并；也可直接把 `dict.json` 放在程序同目录 |
| `-once` | 只注入一次就退出 |
| `-shortcut` | 在桌面生成启动脚本 |
| `-version` | 版本信息 |

## 自定义词表

内置词表现有 **1372 条**，覆盖侧边栏、对话页、下载面板、探索、云盘，以及设置的 30 个分页（常规/外观/个人资料/安全/推荐/实验/通知/快捷键/模型/项目/MCP/集成/云凭据/API/设备/导入/指令/技能/对话/Git/评审/仓库/组织/账单/用量/活动/审计…）。

词表在仓库里按 `assets/dict-01.json` … `assets/dict-09.json` 分片存放（便于 PR 只改一小块），`build.sh` 与 GitHub Actions 会自动合并成 `assets/dict.json` 再嵌入二进制；发版时也会在 `dist/` 里附一份合并后的 `dict.json` 供你直接改。

它是「英文原文 → 中文」的匹配表，放在程序同目录即可自动叠加，或用 `-dict` 指定：

```json
{
  "New thread": "新对话",
  "Captains": "船长",
  "Ask Capy to build or fix something": "让 Capy 帮你实现或修复功能"
}
```

除了整段精确匹配，脚本还内置这些兜底规则，所以词表不必穷举：

| 规则 | 例子 |
| --- | --- |
| 大小写归一、忽略多余空白/换行 | `Cancel` / `cancel`，多行说明 |
| 结尾冒号、省略号、问号自动转中文标点 | `Settings:` → `设置：` |
| 括号包裹整体匹配 | `(Recommended)` → `（推荐）` |
| 数字/相对时间 | `12 threads` → `12 个对话`、`3m ago` → `3 分钟前` |
| 日期时间 | `Dec 23, 10:27 PM` → `12 月 23 日 22:27`、`Nov 24 – Dec 23` → `11 月 24 日 – 12 月 23 日`、`Dec 2026` → `2026 年 12 月` |
| 星期 + 日期 + 时区 + 计数 | `Wednesday, Dec 24, 2025 (Asia/Shanghai), 0 touches` → `周三，2025 年 12 月 24 日（Asia/Shanghai），0 次触碰` |
| 快捷键跳转 | `Jump to tab 1–9` → `跳到标签页 1–9`、`Jump to sidebar thread 1–9` → `跳到侧边栏第 1–9 个对话` |
| 归属句式 | `Everyone at X` → `X 的所有人`、`Email a receipt to X after each payment` → `每次付款后把收据发送到 X` |
| 组合句按逗号拆分逐段翻译 | `Threads from Slack, Desktop app` → `来自 Slack 的对话，桌面应用` |
| 快捷键编辑器句式 | `Edit shortcut for Open settings` → `编辑「打开设置」的快捷键` |

改完重启工具就会重新注入（词表指纹变化会自动重扫，不用重启 Capy）。

## 原理

```
启动 Capy --remote-debugging-port=9333
        │
        ├─ HTTP  /json/list          枚举页面 target
        └─ WS    Runtime.evaluate    注入 window.__CAPY_ZH_DICT + translate.js
                                     └─ MutationObserver 跟随 React 重渲染
                                        只替换文本节点与 aria-label/title/placeholder
                                        跳过 textarea / input / [contenteditable] / pre / code / .prose / .markdown
```

守护循环每 1.5 秒巡查一次：新开标签页、切换路由、刷新后都会自动补注入；注入版本按「词表 + 脚本」的哈希判断，词表一改就重扫。

注入脚本用 `setTimeout` 而不是 `requestAnimationFrame` 安排刷新，并每 4 秒全量补扫一次——窗口在后台被节流时也能把设置页这类整页文案翻完。

## 常见问题

**双击打开还是英文？**
工具只是「带着调试端口启动 Capy」，必须用本工具（或它生成的快捷方式）启动才会注入；直接双击官方图标打开的是原版。

**macOS 提示「无法验证开发者」/ 已损坏？**
CI 产出的二进制未签名，先执行 `xattr -d com.apple.quarantine <文件>`，再 `chmod +x` 运行。若仍被拦，可在「系统设置 → 隐私与安全性」里点「仍要打开」。

**Windows 被 SmartScreen 拦？**
点「更多信息 → 仍要运行」；或对二进制执行 `Unblock-File .\capy-hans-windows-amd64.exe`。

**会不会影响 Capy 自动更新？**
不会。应用包从未被修改，更新走官方通道；更新后重新用本工具启动即可。

**能改成繁体 / 其它语言？**
可以，词表是纯 JSON，`-dict` 传入自己的映射表即可（键为英文原文）。

**怎么彻底卸载？**
结束工具进程、删掉二进制与快捷方式即可；Capy 侧无需任何还原操作。

## 已知限制

- **会中英混排**：品牌名（GitHub、Slack、Linear…）、模型名、主题名、你的仓库/人名/邮箱/组织 ID 等刻意保留英文；其余漏网文案补 `assets/dict-*.json` 或在程序同目录放 `dict.json` 即可
- **首次打开新页面有 1–2 秒英文闪动**：注入需要等 React 渲染完成，之后自动替换
- **需要带调试端口启动**：所以务必用本工具启动 Capy；直接双击官方图标打开的是英文原版
- **调试端口只监听 127.0.0.1**，但开启期间本机任意程序都能连上来操作页面，用完请关掉工具
- **代码片段**：MCP/API 页里的示例代码（`export`、`function` 等）属于代码内容，会被跳过不译
- **Capy 大版本改动 UI 结构**时，个别词条可能需要调整

## 从源码构建

需要 Go 1.21+（合并词表需要 `python3`）：

```bash
./build.sh          # 交叉编译 macOS/Windows 全平台产物到 dist/
```

或推一个 `v*` 标签 / 在 Actions 里手动 Run workflow，GitHub Actions 会自动构建四平台二进制并发布 Release。

## 贡献

只改文案就改 `assets/dict-*.json`（保持 JSON 合法即可，重复键后出现的分片会覆盖前面的）；改匹配逻辑改 `assets/translate.js`。本地执行 `./build.sh` 会自动合并分片再编译。

## 免责声明

本项目为第三方社区汉化工具，与 Capy 官方无关，不修改、不重分发 Capy 的任何文件；仅在运行时向界面注入翻译脚本。请自行评估使用风险。

## English

Capy-Hans is a single-binary, cross-platform runtime localization tool for the Capy desktop app (macOS & Windows).
It launches Capy with a Chrome DevTools Protocol port, injects a translator into the renderer, and translates UI strings only — leaving `app.asar`, code signature and notarization untouched. The dictionary (`assets/dict-*.json`, 1372 entries) is fully open for contributions.

License: MIT.

---

如果这个工具对你有帮助，欢迎点个 [Star ⭐](https://github.com/gesl990/Capy-Hans) 支持，或请作者喝杯咖啡 ☕：[qr.alipay.com/2m612658xxffqij536kgddb](https://qr.alipay.com/2m612658xxffqij536kgddb)。

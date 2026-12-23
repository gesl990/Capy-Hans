# Capy-Hans · Capy 桌面端简体中文汉化

专为 [Capy](https://capy.ai) 桌面客户端做的**零改包**中文汉化工具：单文件、跨平台、不改 `app.asar`、不破坏官方签名与公证、不联网。
技术路线与 [Antigravity-Hans](https://github.com/yuexps/Antigravity-Hans) 一致——通过 Chrome 调试协议（CDP）把翻译脚本注入界面实时替换文案。

- **不改包**：`Capy.app` / `Capy.exe` 一个字节都不动，`ElectronAsarIntegrity` 与代码签名保持原样
- **单文件**：Go 编写，纯标准库，无运行时依赖，下载即用
- **升级基本免维护**：官方更新后重新跑一次即可，词表未覆盖的新文案补词表就行
- **正文隔离**：只翻界面文本，输入框、代码块、AI 回复正文一律跳过

已实测：**macOS（Capy 0.13.2）**。Windows 版按同一协议实现并随仓库自动构建，尚未在真机回归，欢迎提 Issue。

## 下载

在 [Releases](../../releases) 页下载对应平台文件：

| 平台 | 文件 |
| --- | --- |
| macOS Apple Silicon | `capy-hans-macos-arm64` |
| macOS Intel | `capy-hans-macos-amd64` |
| Windows x64 | `capy-hans-windows-amd64.exe` |
| Windows ARM64 | `capy-hans-windows-arm64.exe` |

没看到包？到 Actions → release → **Run workflow** 手动跑一次，完成后会生成 `latest` 发布页。

## 快速开始

### macOS

```bash
chmod +x capy-hans-macos-arm64      # Intel 机器用 amd64
./capy-hans-macos-arm64
```

### Windows

```powershell
capy-hans-windows-amd64.exe
```

首次运行会自动：退出正在运行的 Capy → 带 `--remote-debugging-port=9333` 重新启动 → 持续注入中文。
想回英文：`Ctrl+C` 结束工具，再正常打开 Capy 即可（原包从未被改）。

生成桌面一键启动图标：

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

`dict.json` 是「英文原文 → 中文」的整段精确匹配表，汉化程度就看它。放在程序同目录即可自动叠加，或用 `-dict` 指定：

```json
{
  "New thread": "新对话",
  "Captains": "船长",
  "Ask Capy to build or fix something": "让 Capy 帮你实现或修复功能"
}
```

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

## 已知限制

- **会中英混排**：没收录进词表的英文仍显示原文，靠补 `dict.json` 解决
- **需要带调试端口启动**：所以务必用本工具启动 Capy；直接双击官方图标打开的是英文原版
- **调试端口只监听 127.0.0.1**，但开启期间本机任意程序都能连上来操作页面，用完请关掉工具
- **Capy 大版本改动 UI 结构**时，个别词条可能需要调整

## 从源码构建

需要 Go 1.21+：

```bash
./build.sh          # 交叉编译 macOS/Windows 全平台产物到 dist/
```

或推一个 `v*` 标签 / 在 Actions 里手动 Run workflow，GitHub Actions 会自动构建四平台二进制并发布 Release。

## 免责声明

本项目为第三方社区汉化工具，与 Capy 官方无关，不修改、不重分发 Capy 的任何文件；仅在运行时向界面注入翻译脚本。请自行评估使用风险。

## English

Capy-Hans is a single-binary, cross-platform runtime localization tool for the Capy desktop app.
It launches Capy with a Chrome DevTools Protocol port, injects a translator into the renderer, and translates UI strings only — leaving `app.asar`, code signature and notarization untouched. Layout, concepts and the dictionary (`dict.json`) are fully open for contributions.

License: MIT.

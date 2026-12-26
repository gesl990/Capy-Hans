<div align="center">

# Capy 汉化工具 (Capy-Hans)

专为 **Capy 桌面端**（macOS / Windows）做的**零改包**简体中文汉化工具

双击即用 · 单文件开箱即用 · 无需 Node.js / Python · 不破坏官方签名与公证 · 词表 4514 条

[![Release](https://img.shields.io/github/v/release/gesl990/Capy-Hans?label=Release&color=blue)](https://github.com/gesl990/Capy-Hans/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/gesl990/Capy-Hans/total?label=Downloads&color=brightgreen)](https://github.com/gesl990/Capy-Hans/releases)
[![Stars](https://img.shields.io/github/stars/gesl990/Capy-Hans?color=f59e0b)](https://github.com/gesl990/Capy-Hans/stargazers)
[![CI](https://github.com/gesl990/Capy-Hans/actions/workflows/ci.yml/badge.svg)](https://github.com/gesl990/Capy-Hans/actions/workflows/ci.yml)
[![Platform](https://img.shields.io/badge/Platform-macOS%20%7C%20Windows-555555)](#下载)

**适配版本**　**Capy `0.13.2`**（Electron 45）

[效果预览](#效果预览) · [下载](#下载) · [快速使用](#快速使用) · [命令行参数](#命令行参数) · [自定义词表](#自定义词表) · [常见问题](#常见问题)

通过 Chrome 调试协议（CDP）把翻译脚本注入界面，实时替换文案。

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
| macOS Apple Silicon（推荐） | `Capy-Hans-macos-arm64.zip`（内含 `Capy-Hans.app`） |
| macOS Intel（推荐） | `Capy-Hans-macos-amd64.zip`（内含 `Capy-Hans.app`） |
| macOS 单文件 | `capy-hans-macos-arm64` / `capy-hans-macos-amd64` + `Capy-Hans.command` |
| Windows x64 | `capy-hans-windows-amd64.exe` |
| Windows ARM64 | `capy-hans-windows-arm64.exe` |

**macOS 就下 zip**：解压后得到 `Capy-Hans.app`，双击它就会在终端弹出中文菜单（首次需右键 → 打开一次）。单独下载的裸二进制没有执行权限、又带下载隔离属性，双击确实跑不起来（会被当文本或被 Gatekeeper 拦下），不要直接点它。

每次发布同时附 `dict.json`（可编辑词表）与 `SHA256SUMS`（校验用，`shasum -a 256 -c SHA256SUMS`）。

没看到包？到 Actions → release → **Run workflow** 手动跑一次，完成后会重新生成发布页。

## 快速使用

### macOS：解压 zip，双击就行

1. 在 Releases 里下载对应架构的 zip：Apple Silicon → `Capy-Hans-macos-arm64.zip`，Intel → `Capy-Hans-macos-amd64.zip`
2. 解压得到 `Capy-Hans.app`，拖进「应用程序」文件夹
3. 双击 `Capy-Hans.app`；首次若提示「无法验证的开发者」，在它上面右键 → **打开**（只需一次），之后双击即可
4. 程序会自动在终端里打开中文菜单，输入数字回车即可

也可以沿用旧方式：`Capy-Hans.command`（需和 macOS 二进制放在同一文件夹）。

手动命令行等价写法：

```bash
chmod +x capy-hans-macos-arm64        # Intel 机器换成 amd64
xattr -d com.apple.quarantine capy-hans-macos-arm64   # 首次运行若被拦，去掉下载隔离属性
./capy-hans-macos-amd64                # 不带参数运行 = 中文菜单
./capy-hans-macos-arm64               # 不带参数运行 = 中文菜单
```

### Windows：双击 exe

双击 `capy-hans-windows-amd64.exe`，弹出的窗口里同样是中文菜单；也可以先 `Unblock-File .\capy-hans-windows-amd64.exe` 再双击。

### 菜单里有什么

```
 1) 启动汉化          立即汉化并退出，不占后台
 2) 安装登录自启      后台守护，之后点 Capy 图标也自动汉化
 3) 卸载登录自启      停止守护并删除自启项
 4) 创建中文启动图标  双击即用汉化的 Capy（macOS 进「应用程序」，Windows 进桌面）
 5) 查看守护状态
 6) 版本信息
 0) 退出
```

选 **1** 会自动：退出正在运行的 Capy → 带 `--remote-debugging-port=9333` 重新启动 → 等界面出现后注入翻译脚本 → **注入完成工具立刻退出，不常驻后台**。注入的脚本自带 `MutationObserver` 与 4 秒兜底补扫，之后的页面切换、插件商店里新加载的文案会继续自动翻译。想回英文：菜单 **7** 或 `capy-hans -stop`（通过调试端口把页面还原成英文，原包从未被改）。如果之后重新加载了页面或重开了 Capy，再点一次「Capy 中文」快捷方式即可，或安装登录自启守护。

### 创建「Capy 中文」快捷方式

在菜单里选 **4**，或执行 `capy-hans -shortcut`：

- **macOS**：在 `/Applications`（不可写时退到 `~/Applications`）生成 `Capy 中文.app` 包装应用，图标取自 Capy.app。双击它会以无界面模式启动 Capy、注入汉化，完成后启动器立即退出不占后台；再次双击只会把已汉化的 Capy 窗口带到前台或补注入新页面。日志写入 `~/Library/Logs/capy-hans.log`。
- **Windows**：在桌面生成 `Capy 中文.lnk`，目标为 `conhost.exe --headless capy-hans.exe -nogui`（Win10 1809+，不弹黑框），图标取自 `Capy.exe`；旧系统直接指向 `capy-hans.exe -nogui`。双击即打开已汉化的 Capy。
- 若 Capy 已经以普通方式运行（没开调试端口），快捷方式会先退出它，再以调试模式重新拉起。

选 **2** 是「装一次，以后忘了它」：macOS 写入 `~/Library/LaunchAgents/ai.capy.hans.plist`（登录后自动在后台守护，日志在 `~/Library/Logs/capy-hans.log`），Windows 写入启动文件夹的 `capy-hans.bat`。装上以后**直接点官方 Capy 图标也会被自动接管汉化**——守护进程发现 Capy 没有调试端口，会自己重启它并注入。

## 命令行参数

| 参数 | 说明 |
| --- | --- |
| `-app <路径>` | 指定 Capy 路径，默认自动查找（macOS `/Applications/Capy.app`；Windows `%LOCALAPPDATA%\Capy\Capy.exe` 等） |
| `-port <端口>` | 调试端口，默认 `9333` |
| `-dict <文件>` | 追加词表（JSON），与内置词表合并；也可直接把 `dict.json` 放在程序同目录 |
| `-once` | 只注入一次就退出 |
| `-shortcut` | 生成「Capy 中文」快捷方式（macOS 包装 app / Windows .lnk） |
| `-daemon` | 后台守护模式（常驻、无菜单，登录自启用它） |
| `-stop` | 停止后台守护并把当前界面恢复成英文 |
| `-nogui` | 无界面一次性汉化：启动 Capy、注入后立即退出（供快捷方式调用） |
| `-service <动作>` | 登录自启守护：`install` / `status` / `uninstall` |
| `-version` | 版本信息 |

## 自定义词表

内置词表现有 **4514 条**，覆盖侧边栏、对话页、下载面板、探索、云盘，以及设置的 30 个分页（常规/外观/个人资料/安全/推荐/实验/通知/快捷键/模型/项目/MCP/集成/云凭据/API/设备/导入/指令/技能/对话/Git/评审/仓库/组织/账单/用量/活动/审计…）。

词表在仓库里按 `assets/dict-01.json` … `assets/dict-13.json` 分片存放（便于 PR 只改一小块），`build.sh` 与 GitHub Actions 会自动合并成 `assets/dict.json` 再嵌入二进制；发版时也会在 `dist/` 里附一份合并后的 `dict.json` 供你直接改。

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

守护循环每 1.5 秒巡查一次：新开标签页、切换路由、刷新后都会自动补注入；注入版本按「词表 + 脚本」的哈希判断，词表一改就重扫。调试端口断开（Capy 被关掉或没带端口启动）时会自动重新拉起 Capy，所以登录自启装好以后不用再手动开工具。

注入脚本用 `setTimeout` 而不是 `requestAnimationFrame` 安排刷新，并每 4 秒全量补扫一次——窗口在后台被节流时也能把设置页这类整页文案翻完。

## 常见问题

**双击打开还是英文？**
工具只是「带着调试端口启动 Capy」，必须用本工具启动才会注入。两种做法：双击 `Capy-Hans.app` / `capy-hans-windows-amd64.exe` 再选 1（注入完即退出）；或者生成「Capy 中文」快捷方式，以后双击它启动；也可以菜单里选 2 装一次登录自启，之后点官方图标也会自动汉化。

**macOS 提示「无法验证开发者」/ 已损坏？**
CI 产出的二进制未签名，先执行 `xattr -d com.apple.quarantine <文件>`，再 `chmod +x` 运行。若仍被拦，可在「系统设置 → 隐私与安全性」里点「仍要打开」。

**Windows 被 SmartScreen 拦？**
点「更多信息 → 仍要运行」；或对二进制执行 `Unblock-File .\capy-hans-windows-amd64.exe`。

**会不会影响 Capy 自动更新？**
不会。应用包从未被修改，更新走官方通道；更新后重新用本工具启动即可。

**能改成繁体 / 其它语言？**
可以，词表是纯 JSON，`-dict` 传入自己的映射表即可（键为英文原文）。

**怎么彻底卸载？**
菜单选 3（或 `capy-hans -service uninstall`）卸掉自启守护，再删掉二进制、`.command` / `.bat`、`Capy 中文.app`（Windows 为桌面的 `Capy 中文.lnk`）即可；Capy 侧无需任何还原操作。

## 已知限制

- **会中英混排**：品牌名（GitHub、Slack、Linear…）、模型名、主题名、你的仓库/人名/邮箱/组织 ID 等刻意保留英文；其余漏网文案补 `assets/dict-*.json` 或在程序同目录放 `dict.json` 即可
- **首次打开新页面有 1–2 秒英文闪动**：注入需要等 React 渲染完成，之后自动替换
- **macOS 双击的是 `Capy-Hans.app`**，不是裸二进制；首次打开未签名应用需右键 → 打开一次
- **需要带调试端口启动**：所以务必用本工具启动 Capy；直接双击官方图标打开的是英文原版
- **调试端口只监听 127.0.0.1**，但开启期间本机任意程序都能连上来操作页面，用完请关掉工具
- **代码片段**：MCP/API 页里的示例代码（`export`、`function` 等）属于代码内容，会被跳过不译
- **Capy 大版本改动 UI 结构**时，个别词条可能需要调整

## 从源码构建

需要 Go 1.21+（词表分片直接嵌入二进制，`go build .` 不需要任何额外步骤）：

```bash
go build .          # 直接编译本机可执行文件
go test ./...       # Go 单元测试
node --test tests/  # translate.js 回归测试（需要 Node 20+）
./build.sh          # 交叉编译全平台产物，并生成 macOS .app / zip（macOS 上还会生成 dmg）到 dist/
```

或推一个 `v*` 标签 / 在 Actions 里手动 Run workflow，GitHub Actions 会自动构建四平台二进制与 macOS `.app` 包并发布 Release。

## 贡献

只改文案就改 `assets/dict-*.json`（保持 JSON 合法即可，重复键后出现的分片会覆盖前面的）；改匹配逻辑改 `assets/translate.js` 并同步补 `tests/translate.test.mjs`。本地 `go build .` 会直接嵌入分片，`./build.sh` 还会额外生成发布用的合并词表与 macOS 安装包。

**插件 / 技能商店**的描述来自 Capy 官方目录（<https://capy.ai/explore>）：`python3 scripts/fetch-explore.py` 会抓取当前目录，把新增的描述整句翻译后写入 `assets/dict-explore.json`（插件名保持英文）；GitHub Actions 每周自动跑一次，有新描述时自动开 PR。

## 支持这个项目

如果 Capy-Hans 帮你省去了啃英文界面的时间：

- 点个 **Star** ⭐ 并把它分享给同样在用 Capy 桌面端的朋友——Star 和下载量会帮助更多搜索结果找到这个项目
- 发现没翻译到的地方，欢迎直接提 Issue 或 PR 补 `assets/dict-*.json`
- 相关关键词：Capy 汉化、Capy 中文版、Capy 桌面端简体中文汉化、Capy 中文语言包、Capy-Hans

## 免责声明

本项目为第三方社区汉化工具，与 Capy 官方无关，不修改、不重分发 Capy 的任何文件；仅在运行时向界面注入翻译脚本。请自行评估使用风险。

## English

Capy-Hans is a single-binary, cross-platform runtime localization tool for the Capy desktop app (macOS & Windows).
It launches Capy with a Chrome DevTools Protocol port, injects a translator into the renderer, and translates UI strings only — leaving `app.asar`, code signature and notarization untouched. The dictionary (`assets/dict-*.json`, 4514 entries) is fully open for contributions.

License: MIT.

---

欢迎点个 [Star ⭐](https://github.com/gesl990/Capy-Hans) 支持，或请作者喝杯咖啡 ☕



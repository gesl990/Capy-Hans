#!/bin/bash
# Capy-Hans macOS 启动器：双击即可打开中文菜单
# 需要和 capy-hans-macos-arm64 / capy-hans-macos-amd64 放在同一个文件夹
cd "$(dirname "$0")" || exit 1

echo "Capy-Hans —— Capy 桌面端简体中文汉化（零改包）"
echo

if [ "$(uname -m)" = "arm64" ]; then
  BIN="capy-hans-macos-arm64"
else
  BIN="capy-hans-macos-amd64"
fi

if [ ! -f "$BIN" ]; then
  # 用户把文件改过名时，自动挑同目录里唯一的 capy-hans 主程序
  BIN=$(ls capy-hans-macos-* 2>/dev/null | grep -v '\.command$' | head -n 1)
fi

if [ -z "$BIN" ] || [ ! -f "$BIN" ]; then
  echo "没有在这个文件夹里找到 capy-hans 主程序。"
  echo "请把本文件和对应架构的主程序（capy-hans-macos-arm64 或 capy-hans-macos-amd64）"
  echo "放在同一个文件夹里，然后再双击我。"
  echo
  read -n 1 -s -r -p "按任意键关闭…"
  exit 1
fi

chmod +x "$BIN" 2>/dev/null
xattr -d com.apple.quarantine "$BIN" 2>/dev/null
exec "./$BIN" "$@"

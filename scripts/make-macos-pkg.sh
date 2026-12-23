#!/bin/bash
# 生成 macOS 双击包：Capy-Hans.app 的 zip；在 macOS 上运行时再生成 dmg。
# 用法：scripts/make-macos-pkg.sh <version> <dist-dir>
set -euo pipefail

VERSION="${1:-0.0.0}"
DIST="${2:-dist}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
mkdir -p "$DIST"
DIST="$(cd "$DIST" && pwd)"

for arch in arm64 amd64; do
  bin="$DIST/capy-hans-macos-$arch"
  [ -f "$bin" ] || { echo "缺少 $bin，先编译 macOS 二进制" >&2; exit 1; }

  stage="$(mktemp -d)"
  app="$stage/Capy-Hans.app"
  mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
  cp "$bin" "$app/Contents/MacOS/capy-hans"
  cp packaging/run.command "$app/Contents/Resources/run.command"
  chmod +x "$app/Contents/MacOS/capy-hans" "$app/Contents/Resources/run.command"
  sed "s/__VERSION__/$VERSION/g" packaging/Info.plist > "$app/Contents/Info.plist"

  # Apple Silicon 要求二进制至少有 ad-hoc 签名才能运行
  if command -v codesign >/dev/null 2>&1; then
    codesign --force --deep --sign - "$app" >/dev/null 2>&1 || true
  fi

  rm -f "$DIST/Capy-Hans-macos-$arch.zip"
  ( cd "$stage" && zip -q -X -r "$DIST/Capy-Hans-macos-$arch.zip" Capy-Hans.app )

  if command -v hdiutil >/dev/null 2>&1; then
    rm -f "$DIST/Capy-Hans-macos-$arch.dmg"
    ln -s /Applications "$stage/Applications"
    hdiutil create -quiet -volname "Capy-Hans" -srcfolder "$stage" -ov -format UDZO "$DIST/Capy-Hans-macos-$arch.dmg"
  fi

  rm -rf "$stage"
  echo "→ Capy-Hans-macos-$arch 打包完成"
done

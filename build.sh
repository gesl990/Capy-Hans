#!/usr/bin/env bash
# 交叉编译全平台产物到 dist/
set -euo pipefail
cd "$(dirname "$0")"

GO=${GO:-go}
VERSION=$(grep -oE 'const version = "[0-9]+\.[0-9]+\.[0-9]+"' main.go | grep -oE '[0-9]+\.[0-9]+\.[0-9]+')
mkdir -p dist

# 1) 生成发布附带的合并词表 dist/dict.json（分片已直接嵌入二进制，构建不依赖此步）
python3 scripts/merge-dict.py
cp assets/dict.json dist/dict.json

build() {
  local os=$1 arch=$2 out=$3
  echo "→ $os/$arch"
  GOOS=$os GOARCH=$arch CGO_ENABLED=0 "$GO" build -trimpath -ldflags "-s -w" -o "dist/$out" .
}

build darwin arm64  capy-hans-macos-arm64
build darwin amd64  capy-hans-macos-amd64
build windows amd64 capy-hans-windows-amd64.exe
build windows arm64 capy-hans-windows-arm64.exe

cp packaging/Capy-Hans.command dist/Capy-Hans.command
chmod +x dist/Capy-Hans.command

# 2) 打包 macOS 双击包：Capy-Hans.app 的 zip，macOS 上再出 dmg
bash scripts/make-macos-pkg.sh "$VERSION" dist

(
  cd dist
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 capy-hans-* Capy-Hans-*.zip Capy-Hans-*.dmg dict.json Capy-Hans.command > SHA256SUMS 2>/dev/null || \
      shasum -a 256 capy-hans-* Capy-Hans-*.zip dict.json Capy-Hans.command > SHA256SUMS
  else
    sha256sum capy-hans-* Capy-Hans-*.zip Capy-Hans-*.dmg dict.json Capy-Hans.command > SHA256SUMS 2>/dev/null || \
      sha256sum capy-hans-* Capy-Hans-*.zip dict.json Capy-Hans.command > SHA256SUMS
  fi
)
echo "完成，见 dist/"
ls -lh dist

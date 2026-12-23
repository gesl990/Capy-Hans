#!/usr/bin/env bash
# 交叉编译全平台产物到 dist/
set -euo pipefail
cd "$(dirname "$0")"

GO=${GO:-go}
mkdir -p dist

# 1) 把 assets/dict-*.json 分片合并成内置词表 assets/dict.json（不入库，供 go:embed）
python3 scripts/merge-dict.py

build() {
  local os=$1 arch=$2 out=$3
  echo "→ $os/$arch"
  GOOS=$os GOARCH=$arch CGO_ENABLED=0 "$GO" build -trimpath -ldflags "-s -w" -o "dist/$out" .
}

build darwin arm64  capy-hans-macos-arm64
build darwin amd64  capy-hans-macos-amd64
build windows amd64 capy-hans-windows-amd64.exe
build windows arm64 capy-hans-windows-arm64.exe

cp assets/dict.json dist/dict.json
cp packaging/Capy-Hans.command dist/Capy-Hans.command
chmod +x dist/Capy-Hans.command
( cd dist && shasum -a 256 capy-hans-* dict.json Capy-Hans.command > SHA256SUMS 2>/dev/null || sha256sum capy-hans-* dict.json Capy-Hans.command > SHA256SUMS )
echo "完成，见 dist/"
ls -lh dist

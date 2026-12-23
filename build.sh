#!/usr/bin/env bash
# 交叉编译全平台产物到 dist/
set -euo pipefail
cd "$(dirname "$0")"

GO=${GO:-go}
mkdir -p dist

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
( cd dist && shasum -a 256 capy-hans-* dict.json > SHA256SUMS 2>/dev/null || sha256sum capy-hans-* dict.json > SHA256SUMS )
echo "完成，见 dist/"
ls -lh dist

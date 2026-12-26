#!/bin/bash
# Capy-Hans.app 内部启动器：Finder 双击 app 时由主程序调用，在终端里打开交互菜单
DIR="$(cd "$(dirname "$0")/../MacOS" && pwd)"
exec "$DIR/capy-hans" -menu

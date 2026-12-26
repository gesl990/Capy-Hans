//go:build darwin

package main

import (
	"os"
	"syscall"
	"unsafe"
)

// isTTY 用 ioctl 判断 stdin 是不是真正的终端。
// 不能只看 os.ModeCharDevice：从 Finder 双击 .app 时 stdin 是 /dev/null，
// 它同样是字符设备，会被误判成终端，导致菜单无人可见地立刻退出。
func isTTY() bool {
	var t syscall.Termios
	_, _, errno := syscall.Syscall6(syscall.SYS_IOCTL, os.Stdin.Fd(), uintptr(syscall.TIOCGETA), uintptr(unsafe.Pointer(&t)), 0, 0, 0)
	return errno == 0
}

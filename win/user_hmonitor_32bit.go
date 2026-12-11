//go:build windows && (386 || arm)

package win

import (
	"syscall"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/internal/dll"
)

// [MonitorFromPoint] function.
//
// [MonitorFromPoint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-monitorfrompoint
func MonitorFromPoint(pt POINT, flags co.MONITOR) HMONITOR {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_MonitorFromPoint, "MonitorFromPoint"),
		uintptr(uint32(pt.X)),
		uintptr(uint32(pt.Y)),
		uintptr(flags))
	return HMONITOR(ret)
}

var _user_MonitorFromPoint *syscall.Proc

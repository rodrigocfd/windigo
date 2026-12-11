//go:build windows && (amd64 || arm64)

package win

import (
	"syscall"
	"unsafe"

	"github.com/rodrigocfd/windigo/internal/dll"
	"github.com/rodrigocfd/windigo/internal/utl"
)

// [PtInRect] function.
//
// [PtInRect]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-ptinrect
func PtInRect(rc RECT, pt POINT) bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_PtInRect, "PtInRect"),
		uintptr(unsafe.Pointer(&rc)),
		uintptr(utl.Make64(uint32(pt.X), uint32(pt.Y))))
	return ret != 0
}

var _user_PtInRect *syscall.Proc

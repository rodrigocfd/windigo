//go:build windows && (386 || arm)

package win

import (
	"syscall"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/internal/dll"
)

// [WindowFromPhysicalPoint] function.
//
// [WindowFromPhysicalPoint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-windowfromphysicalpoint
func WindowFromPhysicalPoint(pt POINT) HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_WindowFromPhysicalPoint, "WindowFromPhysicalPoint"),
		uintptr(uint32(pt.X)),
		uintptr(uint32(pt.Y)))
	return HWND(ret)
}

var _user_WindowFromPhysicalPoint *syscall.Proc

// [WindowFromPoint] function.
//
// [WindowFromPoint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-windowfrompoint
func WindowFromPoint(pt POINT) HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_WindowFromPoint, "WindowFromPoint"),
		uintptr(uint32(pt.X)),
		uintptr(uint32(pt.Y)))
	return HWND(ret)
}

var _user_WindowFromPoint *syscall.Proc

// [ChildWindowFromPoint] function.
//
// [ChildWindowFromPoint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-childwindowfrompoint
func (hWnd HWND) ChildWindowFromPoint(pt POINT) (HWND, bool) {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ChildWindowFromPoint, "ChildWindowFromPoint"),
		uintptr(hWnd),
		uintptr(uint32(pt.X)),
		uintptr(uint32(pt.Y)))
	if ret == 0 {
		return HWND(0), false
	}
	return HWND(ret), true
}

var _user_ChildWindowFromPoint *syscall.Proc

// [DragDetect] function.
//
// [DragDetect]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-dragdetect
func (hWnd HWND) DragDetect(pt POINT) bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_DragDetect, "DragDetect"),
		uintptr(hWnd),
		uintptr(uint32(pt.X)),
		uintptr(uint32(pt.Y)))
	return ret != 0
}

var _user_DragDetect *syscall.Proc

// [GetClassLong] function.
//
// [GetClassLong]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getclasslongw
func (hWnd HWND) GetClassLongPtr(index co.GCL) (uintptr, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetClassLongW, "GetClassLongW"),
		uintptr(hWnd),
		uintptr(index))
	if ret == 0 {
		return 0, co.ERROR(err)
	}
	return ret, nil
}

var _user_GetClassLongW *syscall.Proc

// [GetWindowLong] function.
//
// [GetWindowLong]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowlongw
func (hWnd HWND) GetWindowLongPtr(index co.GWLP) (uintptr, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetWindowLongW, "GetWindowLongW"),
		uintptr(hWnd),
		uintptr(index))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return 0, wErr
	}
	return ret, nil
}

var _user_GetWindowLongW *syscall.Proc

// [RealChildWindowFromPoint] function.
//
// [RealChildWindowFromPoint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-realchildwindowfrompoint
func (hWnd HWND) RealChildWindowFromPoint(ptParentClientCoords POINT) HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_RealChildWindowFromPoint, "RealChildWindowFromPoint"),
		uintptr(hWnd),
		uintptr(uint32(ptParentClientCoords.X)),
		uintptr(uint32(ptParentClientCoords.Y)))
	return HWND(ret)
}

var _user_RealChildWindowFromPoint *syscall.Proc

// [SetWindowLong] function.
//
// [SetWindowLong]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowlongw
func (hWnd HWND) SetWindowLongPtr(index co.GWLP, newLong uintptr) (uintptr, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetWindowLongW, "SetWindowLongW"),
		uintptr(hWnd),
		uintptr(index),
		uintptr(int32(newLong)))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return 0, wErr
	}
	return ret, nil
}

var _user_SetWindowLongW *syscall.Proc

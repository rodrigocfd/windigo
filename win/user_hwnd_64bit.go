//go:build windows && (amd64 || arm64)

package win

import (
	"syscall"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/internal/dll"
	"github.com/rodrigocfd/windigo/internal/utl"
)

// [WindowFromPhysicalPoint] function.
//
// [WindowFromPhysicalPoint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-windowfromphysicalpoint
func WindowFromPhysicalPoint(pt POINT) HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_WindowFromPhysicalPoint, "WindowFromPhysicalPoint"),
		uintptr(utl.Make64(uint32(pt.X), uint32(pt.Y))))
	return HWND(ret)
}

var _user_WindowFromPhysicalPoint *syscall.Proc

// [WindowFromPoint] function.
//
// [WindowFromPoint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-windowfrompoint
func WindowFromPoint(pt POINT) HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_WindowFromPoint, "WindowFromPoint"),
		uintptr(utl.Make64(uint32(pt.X), uint32(pt.Y))))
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
		uintptr(utl.Make64(uint32(pt.X), uint32(pt.Y))))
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
		uintptr(utl.Make64(uint32(pt.X), uint32(pt.Y))))
	return ret != 0
}

var _user_DragDetect *syscall.Proc

// [GetClassLongPtr] function.
//
// [GetClassLongPtr]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getclasslongptrw
func (hWnd HWND) GetClassLongPtr(index co.GCL) (uintptr, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetClassLongPtrW, "GetClassLongPtrW"),
		uintptr(hWnd),
		uintptr(index))
	if ret == 0 {
		return 0, co.ERROR(err)
	}
	return ret, nil
}

var _user_GetClassLongPtrW *syscall.Proc

// [GetWindowLongPtr] function.
//
// [GetWindowLongPtr]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowlongptrw
func (hWnd HWND) GetWindowLongPtr(index co.GWLP) (uintptr, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetWindowLongPtrW, "GetWindowLongPtrW"),
		uintptr(hWnd),
		uintptr(index))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return 0, wErr
	}
	return ret, nil
}

var _user_GetWindowLongPtrW *syscall.Proc

// [RealChildWindowFromPoint] function.
//
// [RealChildWindowFromPoint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-realchildwindowfrompoint
func (hWnd HWND) RealChildWindowFromPoint(ptParentClientCoords POINT) HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_RealChildWindowFromPoint, "RealChildWindowFromPoint"),
		uintptr(hWnd),
		uintptr(utl.Make64(uint32(ptParentClientCoords.X), uint32(ptParentClientCoords.Y))))
	return HWND(ret)
}

var _user_RealChildWindowFromPoint *syscall.Proc

// [SetWindowLongPtr] function.
//
// [SetWindowLongPtr]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowlongptrw
func (hWnd HWND) SetWindowLongPtr(index co.GWLP, newLong uintptr) (uintptr, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetWindowLongPtrW, "SetWindowLongPtrW"),
		uintptr(hWnd),
		uintptr(index),
		newLong)
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return 0, wErr
	}
	return ret, nil
}

var _user_SetWindowLongPtrW *syscall.Proc

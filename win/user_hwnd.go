//go:build windows

package win

import (
	"syscall"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/internal/dll"
	"github.com/rodrigocfd/windigo/internal/utl"
	"github.com/rodrigocfd/windigo/wstr"
)

// Handle to a [window].
//
// [window]: https://learn.microsoft.com/en-us/windows/win32/winprog/windows-data-types#hwnd
type HWND HANDLE

// [CreateWindowEx] function.
//
// [CreateWindowEx]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-createwindowexw
func CreateWindowEx(
	exStyle co.WS_EX,
	className ClassName,
	title string,
	style co.WS,
	pos POINT,
	size SIZE,
	parent HWND,
	menu HMENU,
	instance HINSTANCE,
	param LPARAM,
) (HWND, error) {
	var wClassName, wTitle wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_CreateWindowExW, "CreateWindowExW"),
		uintptr(exStyle),
		className.raw(&wClassName),
		uintptr(wTitle.EmptyIsNil(title)),
		uintptr(style),
		uintptr(pos.X),
		uintptr(pos.Y),
		uintptr(size.Cx),
		uintptr(size.Cy),
		uintptr(parent),
		uintptr(menu),
		uintptr(instance),
		uintptr(param))
	if ret == 0 {
		return HWND(0), co.ERROR(err)
	}
	return HWND(ret), nil
}

var _user_CreateWindowExW *syscall.Proc

// [FindWindow] function.
//
// [FindWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-findwindoww
func FindWindow(className ClassName, title string) (HWND, bool) {
	var wClassName, wTitle wstr.BufEncoder
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_FindWindowW, "FindWindowW"),
		className.raw(&wClassName),
		uintptr(wTitle.EmptyIsNil(title)))
	return HWND(ret), ret != 0
}

var _user_FindWindowW *syscall.Proc

// [GetActiveWindow] function.
//
// [GetActiveWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getactivewindow
func GetActiveWindow() HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetActiveWindow, "GetActiveWindow"))
	return HWND(ret)
}

var _user_GetActiveWindow *syscall.Proc

// [GetClipboardOwner] function.
//
// [GetClipboardOwner]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getclipboardowner
func GetClipboardOwner() (HWND, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetClipboardOwner, "GetClipboardOwner"))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return HWND(0), wErr
	}
	return HWND(ret), nil
}

var _user_GetClipboardOwner *syscall.Proc

// [GetDesktopWindow] function.
//
// [GetDesktopWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getdesktopwindow
func GetDesktopWindow() HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetDesktopWindow, "GetDesktopWindow"))
	return HWND(ret)
}

var _user_GetDesktopWindow *syscall.Proc

// [GetFocus] function.
//
// [GetFocus]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getfocus
func GetFocus() HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetFocus, "GetFocus"))
	return HWND(ret)
}

var _user_GetFocus *syscall.Proc

// [GetForegroundWindow] function.
//
// [GetForegroundWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getforegroundwindow
func GetForegroundWindow() HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetForegroundWindow, "GetForegroundWindow"))
	return HWND(ret)
}

var _user_GetForegroundWindow *syscall.Proc

// [GetOpenClipboardWindow] function.
//
// [GetOpenClipboardWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getopenclipboardwindow
func GetOpenClipboardWindow() (HWND, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetOpenClipboardWindow, "GetOpenClipboardWindow"))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return HWND(0), wErr
	}
	return HWND(ret), nil
}

var _user_GetOpenClipboardWindow *syscall.Proc

// [GetShellWindow] function.
//
// [GetShellWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getshellwindow
func GetShellWindow() HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetShellWindow, "GetShellWindow"))
	return HWND(ret)
}

var _user_GetShellWindow *syscall.Proc

// [WindowFromPhysicalPoint] function.
//
// [WindowFromPhysicalPoint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-windowfromphysicalpoint
func WindowFromPhysicalPoint(pt POINT) HWND {
	args := pt.syscallArgs()
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_WindowFromPhysicalPoint, "WindowFromPhysicalPoint"),
		args...)
	return HWND(ret)
}

var _user_WindowFromPhysicalPoint *syscall.Proc

// [WindowFromPoint] function.
//
// [WindowFromPoint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-windowfrompoint
func WindowFromPoint(pt POINT) HWND {
	args := pt.syscallArgs()
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_WindowFromPoint, "WindowFromPoint"),
		args...)
	return HWND(ret)
}

var _user_WindowFromPoint *syscall.Proc

// [AnimateWindow] function.
//
// Panics if time is negative.
//
// [AnimateWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-animatewindow
func (hWnd HWND) AnimateWindow(time int, flags co.AW) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_AnimateWindow, "AnimateWindow"),
		uintptr(hWnd),
		uintptr(uint32(time)),
		uintptr(flags))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_AnimateWindow *syscall.Proc

// [BeginPaint] function.
//
// ⚠️ You must defer [HWND.EndPaint].
//
// Example:
//
//	var hWnd win.HWND // initialized somewhere
//
//	var ps win.PAINTSTRUCT
//	hdc, _ := hWnd.BeginPaint(&ps)
//	defer hWnd.EndPaint(&ps)
//
// [BeginPaint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-beginpaint
func (hWnd HWND) BeginPaint(pPs *PAINTSTRUCT) (HDC, error) {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_BeginPaint, "BeginPaint"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pPs)))
	if ret == 0 {
		return HDC(0), co.ERROR_UNIDENTIFIED_ERROR
	}
	return HDC(ret), nil
}

var _user_BeginPaint *syscall.Proc

// [BringWindowToTop] function.
//
// [BringWindowToTop]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-bringwindowtotop
func (hWnd HWND) BringWindowToTop() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_BringWindowToTop, "BringWindowToTop"),
		uintptr(hWnd))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_BringWindowToTop *syscall.Proc

// [ChangeWindowMessageFilterEx] function.
//
// [ChangeWindowMessageFilterEx]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-changewindowmessagefilterex
func (hWnd HWND) ChangeWindowMessageFilterEx(
	message co.WM,
	action co.MSGFLT,
) (CHANGEFILTERSTRUCT, error) {
	var cfs CHANGEFILTERSTRUCT
	cfs.SetCbSize()

	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_ChangeWindowMessageFilterEx, "ChangeWindowMessageFilterEx"),
		uintptr(hWnd),
		uintptr(message),
		uintptr(action),
		uintptr(unsafe.Pointer(&cfs)))
	if ret == 0 {
		return CHANGEFILTERSTRUCT{}, co.ERROR(err)
	}
	return cfs, nil
}

var _user_ChangeWindowMessageFilterEx *syscall.Proc

// [ChildWindowFromPoint] function.
//
// [ChildWindowFromPoint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-childwindowfrompoint
func (hWnd HWND) ChildWindowFromPoint(pt POINT) (HWND, bool) {
	args := append([]uintptr{uintptr(hWnd)}, pt.syscallArgs()...)
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ChildWindowFromPoint, "ChildWindowFromPoint"),
		args...)
	if ret == 0 {
		return HWND(0), false
	}
	return HWND(ret), true
}

var _user_ChildWindowFromPoint *syscall.Proc

// [ChildWindowFromPointEx] function.
//
// [ChildWindowFromPointEx]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-childwindowfrompointex
func (hWnd HWND) ChildWindowFromPointEx(pt POINT, flags co.CWP) (HWND, bool) {
	args := append(append([]uintptr{uintptr(hWnd)}, pt.syscallArgs()...), uintptr(flags))
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ChildWindowFromPointEx, "ChildWindowFromPointEx"),
		args...)
	if ret == 0 {
		return HWND(0), false
	}
	return HWND(ret), true
}

var _user_ChildWindowFromPointEx *syscall.Proc

// [ClientToScreen] function for [POINT].
//
// [ClientToScreen]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-clienttoscreen
func (hWnd HWND) ClientToScreenPt(pPt *POINT) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ClientToScreen, "ClientToScreen"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pPt)))
	return utl.ZeroAsAnySysError(ret)
}

var _user_ClientToScreen *syscall.Proc

// [ClientToScreen] function for [RECT].
//
// [ClientToScreen]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-clienttoscreen
func (hWnd HWND) ClientToScreenRc(pRc *RECT) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ClientToScreen, "ClientToScreen"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pRc)))
	if ret == 0 {
		return co.ERROR_UNIDENTIFIED_ERROR
	}

	ret, _, _ = syscall.SyscallN(
		dll.User.Load(&_user_ClientToScreen, "ClientToScreen"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(&pRc.Right)))
	return utl.ZeroAsAnySysError(ret)
}

// [CloseWindow] function.
//
// Note that this function will actually minimize the window, not destroy it.
//
// [CloseWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-closewindow
func (hWnd HWND) CloseWindow() error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_CloseWindow, "CloseWindow"),
		uintptr(hWnd))
	return utl.ZeroAsAnySysError(ret)
}

var _user_CloseWindow *syscall.Proc

// [DefDlgProc] function.
//
// [DefDlgProc]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-defdlgprocw
func (hWnd HWND) DefDlgProc(msg co.WM, wParam WPARAM, lParam LPARAM) uintptr {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_DefDlgProcW, "DefDlgProcW"),
		uintptr(hWnd),
		uintptr(msg),
		uintptr(wParam),
		uintptr(lParam))
	return ret
}

var _user_DefDlgProcW *syscall.Proc

// [DefWindowProc] function.
//
// [DefWindowProc]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-defwindowprocw
func (hWnd HWND) DefWindowProc(msg co.WM, wParam WPARAM, lParam LPARAM) uintptr {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_DefWindowProcW, "DefWindowProcW"),
		uintptr(hWnd),
		uintptr(msg),
		uintptr(wParam),
		uintptr(lParam))
	return ret
}

var _user_DefWindowProcW *syscall.Proc

// [DestroyWindow] function.
//
// Note: don't call this function to close a window. The correct way to close a
// window is sending [co.WM_CLOSE].
//
// [DestroyWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-destroywindow
func (hWnd HWND) DestroyWindow() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_DestroyWindow, "DestroyWindow"),
		uintptr(hWnd))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_DestroyWindow *syscall.Proc

// [DragDetect] function.
//
// [DragDetect]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-dragdetect
func (hWnd HWND) DragDetect(pt POINT) bool {
	args := append([]uintptr{uintptr(hWnd)}, pt.syscallArgs()...)
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_DragDetect, "DragDetect"),
		args...)
	return ret != 0
}

var _user_DragDetect *syscall.Proc

// [DrawMenuBar] function.
//
// [DrawMenuBar]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-drawmenubar
func (hWnd HWND) DrawMenuBar() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_DrawMenuBar, "DrawMenuBar"),
		uintptr(hWnd))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_DrawMenuBar *syscall.Proc

// [EnableNonClientDpiScaling] function.
//
// [EnableNonClientDpiScaling]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-enablenonclientdpiscaling
func (hWnd HWND) EnableNonClientDpiScaling() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_EnableNonClientDpiScaling, "EnableNonClientDpiScaling"),
		uintptr(hWnd))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_EnableNonClientDpiScaling *syscall.Proc

// [EnableWindow] function.
//
// [EnableWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-enablewindow
func (hWnd HWND) EnableWindow(enable bool) bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_EnableWindow, "EnableWindow"),
		uintptr(hWnd), utl.BoolToUintptr(enable))
	return ret != 0 // the window was previously disabled?
}

var _user_EnableWindow *syscall.Proc

// [EndDialog] function.
//
// [EndDialog]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-enddialog
func (hWnd HWND) EndDialog(result uintptr) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_EndDialog, "EndDialog"),
		uintptr(hWnd),
		result)
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_EndDialog *syscall.Proc

// [EndPaint] function.
//
// Paired with [HWND.BeginPaint].
//
// [EndPaint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-endpaint
func (hWnd HWND) EndPaint(pPs *PAINTSTRUCT) {
	_, _, _ = syscall.SyscallN(
		dll.User.Load(&_user_EndPaint, "EndPaint"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pPs)))
}

var _user_EndPaint *syscall.Proc

// [EnumChildWindows] function.
//
// [EnumChildWindows]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-enumchildwindows
func (hWnd HWND) EnumChildWindows() []HWND {
	pPack := &callbackPack_EnumChildWindows{
		arr: make([]HWND, 0),
	}

	_, _, _ = syscall.SyscallN(
		dll.User.Load(&_user_EnumChildWindows, "EnumChildWindows"),
		uintptr(hWnd),
		callbackGet_EnumChildWindows(),
		uintptr(unsafe.Pointer(pPack)))
	return pPack.arr
}

var _user_EnumChildWindows *syscall.Proc

type callbackPack_EnumChildWindows struct{ arr []HWND }

var callback_EnumChildWindows uintptr

func callbackGet_EnumChildWindows() uintptr {
	if callback_EnumChildWindows == 0 {
		callback_EnumChildWindows = syscall.NewCallback(
			func(hChild HWND, lParam LPARAM) uintptr {
				pPack := (*callbackPack_EnumChildWindows)(unsafe.Pointer(lParam))
				pPack.arr = append(pPack.arr, hChild)
				return 1
			},
		)
	}
	return callback_EnumChildWindows
}

// Calls [HWND.GetWindowLongPtr] to retrieve the window extended style.
func (hWnd HWND) ExStyle() (co.WS_EX, error) {
	exStyle, err := hWnd.GetWindowLongPtr(co.GWLP_EXSTYLE)
	return co.WS_EX(exStyle), err
}

// [FlashWindow] function.
//
// [FlashWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-flashwindow
func (hWnd HWND) FlashWindow(invert bool) bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_FlashWindow, "FlashWindow"),
		uintptr(hWnd),
		utl.BoolToUintptr(invert))
	return ret != 0
}

var _user_FlashWindow *syscall.Proc

// [GetAncestor] function.
//
// [GetAncestor]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getancestor
func (hWnd HWND) GetAncestor(gaFlags co.GA) (HWND, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetAncestor, "GetAncestor"),
		uintptr(hWnd),
		uintptr(gaFlags))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return HWND(0), wErr
	}
	return HWND(ret), nil
}

var _user_GetAncestor *syscall.Proc

// [GetClassName] function.
//
// [GetClassName]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getclassnamew
func (hWnd HWND) GetClassName() (string, error) {
	var wBuf wstr.BufDecoder
	wBuf.Alloc(wstr.BUF_MAX)

	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetClassNameW, "GetClassNameW"),
		uintptr(hWnd),
		uintptr(wBuf.Ptr()),
		uintptr(int32(wBuf.Len())))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return "", wErr
	}
	return wBuf.String(), nil
}

var _user_GetClassNameW *syscall.Proc

// [GetClientRect] function.
//
// [GetClientRect]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getclientrect
func (hWnd HWND) GetClientRect() (RECT, error) {
	var rc RECT
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetClientRect, "GetClientRect"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(&rc)))
	if ret == 0 {
		return RECT{}, co.ERROR(err)
	}
	return rc, nil
}

var _user_GetClientRect *syscall.Proc

// [GetDC] function.
//
// ⚠️ You must defer [HWND.ReleaseDC].
//
// Example:
//
// Retrieving the DC of the entire screen:
//
//	hdcScreen, _ := win.HWND(0).GetDC()
//	defer win.HWND(0).ReleaseDC(hdcScreen)
//
// [GetDC]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getdc
func (hWnd HWND) GetDC() (HDC, error) {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetDC, "GetDC"),
		uintptr(hWnd))
	if ret == 0 {
		return HDC(0), co.ERROR_UNIDENTIFIED_ERROR
	}
	return HDC(ret), nil
}

var _user_GetDC *syscall.Proc

// [GetDCEx] function.
//
// ⚠️ You must defer [HWND.ReleaseDC].
//
// [GetDCEx]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getdc
func (hWnd HWND) GetDCEx(hRgnClip HRGN, flags co.DCX) (HDC, error) {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetDCEx, "GetDCEx"),
		uintptr(hWnd),
		uintptr(hRgnClip),
		uintptr(flags))
	if ret == 0 {
		return HDC(0), co.ERROR_UNIDENTIFIED_ERROR
	}
	return HDC(ret), nil
}

var _user_GetDCEx *syscall.Proc

// [GetDlgCtrlID] function.
//
// [GetDlgCtrlID]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getdlgctrlid
func (hWnd HWND) GetDlgCtrlID() (uint16, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetDlgCtrlID, "GetDlgCtrlID"),
		uintptr(hWnd))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return 0, wErr
	}
	return uint16(ret), nil
}

var _user_GetDlgCtrlID *syscall.Proc

// [GetDlgItem] function.
//
// [GetDlgItem]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getdlgitem
func (hWnd HWND) GetDlgItem(dlgId uint16) (HWND, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetDlgItem, "GetDlgItem"),
		uintptr(hWnd),
		uintptr(int32(dlgId)))
	if ret == 0 {
		return HWND(0), co.ERROR(err)
	}
	return HWND(ret), nil
}

var _user_GetDlgItem *syscall.Proc

// [GetDpiForWindow] function.
//
// [GetDpiForWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getdpiforwindow
func (hWnd HWND) GetDpiForWindow() int {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetDpiForWindow, "GetDpiForWindow"),
		uintptr(hWnd))
	return int(uint32(ret))
}

var _user_GetDpiForWindow *syscall.Proc

// [GetLastActivePopup] function.
//
// [GetLastActivePopup]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getlastactivepopup
func (hWnd HWND) GetLastActivePopup() HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetLastActivePopup, "GetLastActivePopup"),
		uintptr(hWnd))
	return HWND(ret)
}

var _user_GetLastActivePopup *syscall.Proc

// [GetLayeredWindowAttributes] function.
//
// [GetLayeredWindowAttributes]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getlayeredwindowattributes
func (hWnd HWND) GetLayeredWindowAttributes() (COLORREF, byte, co.LWA, error) {
	var crKey COLORREF
	var bAlpha byte
	var dwFlags co.LWA

	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetLayeredWindowAttributes, "GetLayeredWindowAttributes"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(&crKey)),
		uintptr(unsafe.Pointer(&bAlpha)),
		uintptr(unsafe.Pointer(&dwFlags)))
	if ret == 0 {
		return COLORREF(0), 0, co.LWA(0), co.ERROR(err)
	}
	return crKey, bAlpha, dwFlags, nil
}

var _user_GetLayeredWindowAttributes *syscall.Proc

// [GetMenu] function.
//
// [GetMenu]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getmenu
func (hWnd HWND) GetMenu() HMENU {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetMenu, "GetMenu"),
		uintptr(hWnd))
	return HMENU(ret)
}

var _user_GetMenu *syscall.Proc

// [GetNextDlgGroupItem] function.
//
// [GetNextDlgGroupItem]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getnextdlggroupitem
func (hWnd HWND) GetNextDlgGroupItem(hChild HWND, isPrevious bool) (HWND, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetNextDlgGroupItem, "GetNextDlgGroupItem"),
		uintptr(hWnd),
		uintptr(hChild),
		utl.BoolToUintptr(isPrevious))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return HWND(0), wErr
	}
	return HWND(ret), nil
}

var _user_GetNextDlgGroupItem *syscall.Proc

// [GetNextDlgTabItem] function.
//
// [GetNextDlgTabItem]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getnextdlgtabitem
func (hWnd HWND) GetNextDlgTabItem(hChild HWND, isPrevious bool) (HWND, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetNextDlgTabItem, "GetNextDlgTabItem"),
		uintptr(hWnd),
		uintptr(hChild),
		utl.BoolToUintptr(isPrevious))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return HWND(0), wErr
	}
	return HWND(ret), nil
}

var _user_GetNextDlgTabItem *syscall.Proc

// [GetParent] function.
//
// [GetParent]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getparent
func (hWnd HWND) GetParent() (HWND, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetParent, "GetParent"),
		uintptr(hWnd))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return HWND(0), wErr
	}
	return HWND(ret), nil
}

var _user_GetParent *syscall.Proc

// [GetScrollInfo] function.
//
// [GetScrollInfo]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getscrollinfo
func (hWnd HWND) GetScrollInfo(bar co.SBB, pSi *SCROLLINFO) error {
	pSi.SetCbSize() // safety
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetScrollInfo, "GetScrollInfo"),
		uintptr(hWnd),
		uintptr(bar),
		uintptr(unsafe.Pointer(pSi)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_GetScrollInfo *syscall.Proc

// [GetTitleBarInfo] function.
//
// [GetTitleBarInfo]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-gettitlebarinfo
func (hWnd HWND) GetTitleBarInfo() (TITLEBARINFO, error) {
	var ti TITLEBARINFO
	ti.SetCbSize()

	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetTitleBarInfo, "GetTitleBarInfo"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(&ti)))
	if ret == 0 {
		return TITLEBARINFO{}, co.ERROR(err)
	}
	return ti, nil
}

var _user_GetTitleBarInfo *syscall.Proc

// [GetTopWindow] function.
//
// [GetTopWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-gettopwindow
func (hWnd HWND) GetTopWindow() (HWND, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetTopWindow, "GetTopWindow"),
		uintptr(hWnd))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return HWND(0), wErr
	}
	return HWND(ret), nil
}

var _user_GetTopWindow *syscall.Proc

// [GetWindow] function.
//
// [GetWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindow
func (hWnd HWND) GetWindow(cmd co.GW) (HWND, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetWindow, "GetWindow"),
		uintptr(hWnd),
		uintptr(cmd))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return HWND(0), wErr
	}
	return HWND(ret), nil
}

var _user_GetWindow *syscall.Proc

// [GetWindowDpiAwarenessContext] function.
//
// [GetWindowDpiAwarenessContext]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowdpiawarenesscontext
func (hWnd HWND) GetWindowDpiAwarenessContext() co.DPI_AWARENESS_CONTEXT {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetWindowDpiAwarenessContext, "GetWindowDpiAwarenessContext"),
		uintptr(hWnd))
	return co.DPI_AWARENESS_CONTEXT(ret)
}

var _user_GetWindowDpiAwarenessContext *syscall.Proc

// [GetWindowDpiHostingBehavior] function.
//
// [GetWindowDpiHostingBehavior]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowdpihostingbehavior
func (hWnd HWND) GetWindowDpiHostingBehavior() co.DPI_HOSTING_BEHAVIOR {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetWindowDpiHostingBehavior, "GetWindowDpiHostingBehavior"),
		uintptr(hWnd))
	return co.DPI_HOSTING_BEHAVIOR(ret)
}

var _user_GetWindowDpiHostingBehavior *syscall.Proc

// [GetWindowDC] function.
//
// ⚠️ You must defer [HWND.ReleaseDC].
//
// [GetWindowDC]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowdc
func (hWnd HWND) GetWindowDC() (HDC, error) {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetWindowDC, "GetWindowDC"),
		uintptr(hWnd))
	if ret == 0 {
		return HDC(0), co.ERROR_UNIDENTIFIED_ERROR
	}
	return HDC(ret), nil
}

var _user_GetWindowDC *syscall.Proc

// [GetWindowDisplayAffinity] function.
//
// [GetWindowDisplayAffinity]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowdisplayaffinity
func (hWnd HWND) GetWindowDisplayAffinity() (co.WDA, error) {
	var da co.WDA
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetWindowDisplayAffinity, "GetWindowDisplayAffinity"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(&da)))
	if ret == 0 {
		return co.WDA(0), co.ERROR(err)
	}
	return da, nil
}

var _user_GetWindowDisplayAffinity *syscall.Proc

// [GetWindowPlacement] function.
//
// [GetWindowPlacement]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowplacement
func (hWnd HWND) GetWindowPlacement() (WINDOWPLACEMENT, error) {
	var wp WINDOWPLACEMENT
	wp.SetLength()

	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetWindowPlacement, "GetWindowPlacement"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(&wp)))
	if ret == 0 {
		return WINDOWPLACEMENT{}, co.ERROR(err)
	}
	return wp, nil
}

var _user_GetWindowPlacement *syscall.Proc

// [GetWindowRect] function.
//
// [GetWindowRect]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowrect
func (hWnd HWND) GetWindowRect() (RECT, error) {
	var rc RECT
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetWindowRect, "GetWindowRect"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(&rc)))
	if ret == 0 {
		return RECT{}, co.ERROR(err)
	}
	return rc, nil
}

var _user_GetWindowRect *syscall.Proc

// [GetWindowText] function.
//
// Calls [HWND.GetWindowTextLength] to allocate the memory block.
//
// [GetWindowText]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowtextw
func (hWnd HWND) GetWindowText() (string, error) {
	bufSz, errLen := hWnd.GetWindowTextLength()
	if errLen != nil {
		return "", errLen
	}
	bufSz += 1 // needed buffer, also counting terminating null

	var wBuf wstr.BufDecoder
	wBuf.Alloc(bufSz)

	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetWindowTextW, "GetWindowTextW"),
		uintptr(hWnd),
		uintptr(wBuf.Ptr()),
		uintptr(int32(bufSz)))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return "", wErr
	}
	return wBuf.String(), nil
}

var _user_GetWindowTextW *syscall.Proc

// [GetWindowTextLength] function.
//
// You usually don't need to call this function since [HWND.GetWindowText] already
// calls it to allocate the memory block.
//
// [GetWindowTextLength]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowtextlengthw
func (hWnd HWND) GetWindowTextLength() (int, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetWindowTextLengthW, "GetWindowTextLengthW"),
		uintptr(hWnd))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return 0, wErr
	}
	return int(int32(ret)), nil
}

var _user_GetWindowTextLengthW *syscall.Proc

// [GetWindowThreadProcessId] function.
//
// [GetWindowThreadProcessId]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowthreadprocessid
func (hWnd HWND) GetWindowThreadProcessId() (threadId, processId uint32, wErr error) {
	var pid uint32
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetWindowThreadProcessId, "GetWindowThreadProcessId"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(&pid)))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return 0, 0, wErr
	}
	return uint32(ret), pid, nil
}

var _user_GetWindowThreadProcessId *syscall.Proc

// [HideCaret] function.
//
// [HideCaret]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-hidecaret
func (hWnd HWND) HideCaret() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_HideCaret, "HideCaret"),
		uintptr(hWnd))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_HideCaret *syscall.Proc

// Calls [HWND.GetWindowLongPtr] to retrieve the instance to which this window
// belongs.
func (hWnd HWND) HInstance() (HINSTANCE, error) {
	hInst, err := hWnd.GetWindowLongPtr(co.GWLP_HINSTANCE)
	return HINSTANCE(hInst), err
}

// [InheritWindowMonitor] function.
//
// [InheritWindowMonitor]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-inheritwindowmonitor
func (hWnd HWND) InheritWindowMonitor(hWndInherit HWND) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_InheritWindowMonitor, "InheritWindowMonitor"),
		uintptr(hWnd))
	return utl.ZeroAsAnySysError(ret)
}

var _user_InheritWindowMonitor *syscall.Proc

// [InvalidateRect] function.
//
// [InvalidateRect]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-invalidaterect
func (hWnd HWND) InvalidateRect(pRc *RECT, erase bool) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_InvalidateRect, "InvalidateRect"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pRc)),
		utl.BoolToUintptr(erase))
	return utl.ZeroAsAnySysError(ret)
}

var _user_InvalidateRect *syscall.Proc

// [IsChild] function.
//
// [IsChild]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-ischild
func (hWnd HWND) IsChild(hChild HWND) bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_IsChild, "IsChild"),
		uintptr(hWnd),
		uintptr(hChild))
	return ret != 0
}

var _user_IsChild *syscall.Proc

// Calls [HWND.GetClassLongPtr] and checks the [ATOM] against WC_DIALOG.
func (hWnd HWND) IsDialog() (bool, error) {
	uAtom, err := hWnd.GetClassLongPtr(co.GCL_ATOM)
	if err != nil {
		return false, err
	}
	return uint16(uAtom) == utl.WC_DIALOG, nil
}

// [IsDialogMessage] function.
//
// [IsDialogMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-isdialogmessagew
func (hWnd HWND) IsDialogMessage(pMsg *MSG) bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_IsDialogMessageW, "IsDialogMessageW"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pMsg)))
	return ret != 0
}

var _user_IsDialogMessageW *syscall.Proc

// [IsIconic] function.
//
// [IsIconic]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-isiconic
func (hWnd HWND) IsIconic() bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_IsIconic, "IsIconic"),
		uintptr(hWnd))
	return ret != 0
}

var _user_IsIconic *syscall.Proc

// [IsWindow] function.
//
// [IsWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-iswindow
func (hWnd HWND) IsWindow() bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_IsWindow, "IsWindow"),
		uintptr(hWnd))
	return ret != 0
}

var _user_IsWindow *syscall.Proc

// [IsWindowVisible] function.
//
// [IsWindowVisible]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-iswindowvisible
func (hWnd HWND) IsWindowVisible() bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_IsWindowVisible, "IsWindowVisible"),
		uintptr(hWnd))
	return ret != 0
}

var _user_IsWindowVisible *syscall.Proc

// [IsZoomed] function.
//
// [IsZoomed]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-iszoomed
func (hWnd HWND) IsZoomed() bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_IsZoomed, "IsZoomed"),
		uintptr(hWnd))
	return ret != 0
}

var _user_IsZoomed *syscall.Proc

// [KillTimer] function.
//
// The timer is started with [HWND.SetTimer].
//
// [SetTimer]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-settimer
func (hWnd HWND) KillTimer(timerId int) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_KillTimer, "KillTimer"),
		uintptr(hWnd),
		uintptr(timerId))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_KillTimer *syscall.Proc

// [LogicalToPhysicalPointForPerMonitorDPI] function.
//
// [LogicalToPhysicalPointForPerMonitorDPI]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-logicaltophysicalpointforpermonitordpi
func (hWnd HWND) LogicalToPhysicalPointForPerMonitorDPI(pPt *POINT) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_LogicalToPhysicalPointForPerMonitorDPI, "LogicalToPhysicalPointForPerMonitorDPI"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pPt)))
	return utl.ZeroAsAnySysError(ret)
}

var _user_LogicalToPhysicalPointForPerMonitorDPI *syscall.Proc

// [MapDialogRect] function.
//
// [MapDialogRect]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-mapdialogrect
func (hWnd HWND) MapDialogRect(pRc *RECT) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_MapDialogRect, "MapDialogRect"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pRc)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_MapDialogRect *syscall.Proc

// [MessageBox] function.
//
// [MessageBox]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-messageboxw
func (hWnd HWND) MessageBox(text, caption string, uType co.MB) (co.ID, error) {
	var wText, wCaption wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_MessageBoxW, "MessageBoxW"),
		uintptr(hWnd),
		uintptr(wText.EmptyIsNil(text)),
		uintptr(wCaption.EmptyIsNil(caption)),
		uintptr(uType))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return co.ID(0), wErr
	}
	return co.ID(ret), nil
}

var _user_MessageBoxW *syscall.Proc

// [MonitorFromWindow] function.
//
// [MonitorFromWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-monitorfromwindow
func (hWnd HWND) MonitorFromWindow(flags co.MONITOR) HMONITOR {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_MonitorFromWindow, "MonitorFromWindow"),
		uintptr(hWnd),
		uintptr(flags))
	return HMONITOR(ret)
}

var _user_MonitorFromWindow *syscall.Proc

// [MoveWindow] function.
//
// [MoveWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-movewindow
func (hWnd HWND) MoveWindow(pos POINT, sz SIZE, repaint bool) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_MoveWindow, "MoveWindow"),
		uintptr(hWnd),
		uintptr(pos.X),
		uintptr(pos.Y),
		uintptr(sz.Cx),
		uintptr(sz.Cy),
		utl.BoolToUintptr(repaint))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_MoveWindow *syscall.Proc

// [PhysicalToLogicalPointForPerMonitorDPI] function.
//
// [PhysicalToLogicalPointForPerMonitorDPI]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-physicaltologicalpointforpermonitordpi
func (hWnd HWND) PhysicalToLogicalPointForPerMonitorDPI(pPt *POINT) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_PhysicalToLogicalPointForPerMonitorDPI, "PhysicalToLogicalPointForPerMonitorDPI"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pPt)))
	return utl.ZeroAsAnySysError(ret)
}

var _user_PhysicalToLogicalPointForPerMonitorDPI *syscall.Proc

// [PostMessage] function.
//
// [PostMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-postmessagew
func (hWnd HWND) PostMessage(msg co.WM, wParam WPARAM, lParam LPARAM) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_PostMessageW, "PostMessageW"),
		uintptr(hWnd),
		uintptr(msg),
		uintptr(wParam),
		uintptr(lParam))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_PostMessageW *syscall.Proc

// [RealChildWindowFromPoint] function.
//
// [RealChildWindowFromPoint]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-realchildwindowfrompoint
func (hWnd HWND) RealChildWindowFromPoint(ptParentClientCoords POINT) HWND {
	args := append([]uintptr{uintptr(hWnd)}, ptParentClientCoords.syscallArgs()...)
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_RealChildWindowFromPoint, "RealChildWindowFromPoint"),
		args...)
	return HWND(ret)
}

var _user_RealChildWindowFromPoint *syscall.Proc

// [RedrawWindow] function.
//
// [RedrawWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-redrawwindow
func (hWnd HWND) RedrawWindow(pRcUpdate *RECT, hrgnUpdate HRGN, flags co.RDW) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_RedrawWindow, "RedrawWindow"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pRcUpdate)),
		uintptr(hrgnUpdate),
		uintptr(flags))
	return utl.ZeroAsAnySysError(ret)
}

var _user_RedrawWindow *syscall.Proc

// [ReleaseDC] function.
//
// [ReleaseDC]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-releasedc
func (hWnd HWND) ReleaseDC(hdc HDC) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ReleaseDC, "ReleaseDC"),
		uintptr(hWnd),
		uintptr(hdc))
	return utl.ZeroAsAnySysError(ret)
}

var _user_ReleaseDC *syscall.Proc

// [ScreenToClient] function for [POINT].
//
// [ScreenToClient]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-screentoclient
func (hWnd HWND) ScreenToClientPt(pPt *POINT) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ScreenToClient, "ScreenToClient"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pPt)))
	return utl.ZeroAsAnySysError(ret)
}

var _user_ScreenToClient *syscall.Proc

// [ScreenToClient] function for [RECT].
//
// [ScreenToClient]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-screentoclient
func (hWnd HWND) ScreenToClientRc(pRc *RECT) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ScreenToClient, "ScreenToClient"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pRc)))
	if ret == 0 {
		return co.ERROR_UNIDENTIFIED_ERROR
	}

	ret, _, _ = syscall.SyscallN(
		dll.User.Load(&_user_ScreenToClient, "ScreenToClient"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(&pRc.Right)))
	return utl.ZeroAsAnySysError(ret)
}

// [SendMessage] function.
//
// [SendMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendmessagew
func (hWnd HWND) SendMessage(msg co.WM, wParam WPARAM, lParam LPARAM) (uintptr, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SendMessageW, "SendMessageW"),
		uintptr(hWnd),
		uintptr(msg),
		uintptr(wParam),
		uintptr(lParam))
	if wErr := co.ERROR(err); wErr == co.ERROR_ACCESS_DENIED {
		return 0, wErr
	}
	return ret, nil
}

var _user_SendMessageW *syscall.Proc

// [SetCapture] function.
//
// Paired with [ReleaseCapture].
//
// [SetCapture]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setcapture
func (hWnd HWND) SetCapture() HWND {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_SetCapture, "SetCapture"),
		uintptr(hWnd))
	return HWND(ret)
}

var _user_SetCapture *syscall.Proc

// [SetFocus] function.
//
// Returns a handle to the previously focused window.
//
// [SetFocus]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setfocus
func (hWnd HWND) SetFocus() (HWND, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetFocus, "SetFocus"),
		uintptr(hWnd))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return HWND(0), wErr
	} else {
		return HWND(ret), nil
	}
}

var _user_SetFocus *syscall.Proc

// [SetForegroundWindow] function.
//
// Returns true if the window was brought to the foreground.
//
// [SetForegroundWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setforegroundwindow
func (hWnd HWND) SetForegroundWindow() bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_SetForegroundWindow, "SetForegroundWindow"),
		uintptr(hWnd))
	return ret != 0
}

var _user_SetForegroundWindow *syscall.Proc

// [SetLayeredWindowAttributes] function.
//
// [SetLayeredWindowAttributes: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setlayeredwindowattributes
func (hWnd HWND) SetLayeredWindowAttributes(crKey COLORREF, bAlpha byte, flags co.LWA) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetLayeredWindowAttributes, "SetLayeredWindowAttributes"),
		uintptr(hWnd),
		uintptr(crKey),
		uintptr(bAlpha),
		uintptr(flags))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SetLayeredWindowAttributes *syscall.Proc

// [SetMenu] function.
//
// [SetMenu]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setmenu
func (hWnd HWND) SetMenu(hMenu HMENU) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetMenu, "SetMenu"),
		uintptr(hWnd),
		uintptr(hMenu))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SetMenu *syscall.Proc

// [SetParent] function.
//
// [SetParent]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setparent
func (hWnd HWND) SetParent(hNewParent HWND) (HWND, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetParent, "SetParent"),
		uintptr(hWnd),
		uintptr(hNewParent))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return HWND(0), wErr
	}
	return HWND(ret), nil
}

var _user_SetParent *syscall.Proc

// [SetScrollInfo] function.
//
// [SetScrollInfo]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setscrollinfo
func (hWnd HWND) SetScrollInfo(bar co.SBB, pSi *SCROLLINFO, redraw bool) int {
	pSi.SetCbSize() // safety
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_SetScrollInfo, "SetScrollInfo"),
		uintptr(hWnd),
		uintptr(bar),
		uintptr(unsafe.Pointer(pSi)),
		utl.BoolToUintptr(redraw))
	return int(int32(ret))
}

var _user_SetScrollInfo *syscall.Proc

// [SetTimer] function.
//
// The timer can be stopped with [HWND.KillTimer].
//
// Note that TIMERPROC callback is not supported. The reason is that the usage
// of such callback would imply in allocating a block of memory that would never
// be freed, thus leaking memory.
//
// In order to respond to the timer events, handle the WM_TIMER message on your
// window, passing the timerId.
//
// Example:
//
//	const TIMER_ID = 5
//
//	func main() {
//		runtime.LockOSThread()
//
//		wnd := ui.NewMain(
//			ui.OptsMain().
//				Title("Hello world").
//				Size(ui.Dpi(500, 400)),
//		)
//
//		wnd.On().WmCreate(func(_ ui.WmCreate) int {
//			wnd.Hwnd().SetTimer(TIMER_ID, 1000)
//			return 0
//		})
//
//		wnd.On().WmTimer(TIMER_ID, func() {
//			println("Timer called!")
//		})
//
//		wnd.RunAsMain()
//	}
//
// [SetTimer]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-settimer
func (hWnd HWND) SetTimer(timerId, msTimeout int) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetTimer, "SetTimer"),
		uintptr(hWnd),
		uintptr(timerId),
		uintptr(uint32(msTimeout)),
		0) // no TIMERPROC
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SetTimer *syscall.Proc

// [SetWindowDisplayAffinity] function.
//
// [SetWindowDisplayAffinity]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowdisplayaffinity
func (hWnd HWND) SetWindowDisplayAffinity(da co.WDA) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetWindowDisplayAffinity, "SetWindowDisplayAffinity"),
		uintptr(hWnd),
		uintptr(da))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SetWindowDisplayAffinity *syscall.Proc

// [SetWindowFeedbackSetting] function.
//
// [SetWindowFeedbackSetting]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowfeedbacksetting
func (hWnd HWND) SetWindowFeedbackSetting(feedback co.FEEDBACK, opt co.FEEDBACK_OPT) error {
	var sz uint32
	if opt == co.FEEDBACK_OPT_FALSE || opt == co.FEEDBACK_OPT_TRUE {
		sz = uint32(unsafe.Sizeof(BOOL(0)))
	}

	var config BOOL
	var pConfig unsafe.Pointer
	if opt == co.FEEDBACK_OPT_FALSE || opt == co.FEEDBACK_OPT_TRUE {
		config = BOOL(opt)
		pConfig = unsafe.Pointer(&config)
	}

	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_SetWindowFeedbackSetting, "SetWindowFeedbackSetting"),
		uintptr(hWnd),
		uintptr(feedback),
		0,
		uintptr(sz),
		uintptr(pConfig))
	return utl.ZeroAsAnySysError(ret)
}

var _user_SetWindowFeedbackSetting *syscall.Proc

// [SetWindowPlacement] function.
//
// [SetWindowPlacement]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowplacement
func (hWnd HWND) SetWindowPlacement(pWp *WINDOWPLACEMENT) error {
	pWp.SetLength() // safety
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetWindowPlacement, "SetWindowPlacement"),
		uintptr(hWnd),
		uintptr(unsafe.Pointer(pWp)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SetWindowPlacement *syscall.Proc

// [SetWindowPos] function.
//
// [SetWindowPos]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowpos
func (hWnd HWND) SetWindowPos(hwndInsertAfter HWND, pos POINT, size SIZE, flags co.SWP) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetWindowPos, "SetWindowPos"),
		uintptr(hWnd),
		uintptr(hwndInsertAfter),
		uintptr(pos.X),
		uintptr(pos.Y),
		uintptr(size.Cx),
		uintptr(size.Cy),
		uintptr(flags))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SetWindowPos *syscall.Proc

// [SetWindowRgn] function.
//
// [SetWindowRgn]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowrgn
func (hWnd HWND) SetWindowRgn(hRgn HRGN, redraw bool) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_SetWindowRgn, "SetWindowRgn"),
		uintptr(hWnd),
		uintptr(hRgn),
		utl.BoolToUintptr(redraw))
	return utl.ZeroAsAnySysError(ret)
}

var _user_SetWindowRgn *syscall.Proc

// [SetWindowText] function.
//
// [SetWindowText]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowtextw
func (hWnd HWND) SetWindowText(text string) error {
	var wText wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetWindowTextW, "SetWindowTextW"),
		uintptr(hWnd),
		uintptr(wText.EmptyIsNil(text)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SetWindowTextW *syscall.Proc

// [ShowCaret] function.
//
// [ShowCaret]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-showcaret
func (hWnd HWND) ShowCaret() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_ShowCaret, "ShowCaret"),
		uintptr(hWnd))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_ShowCaret *syscall.Proc

// [ShowOwnedPopups] function.
//
// [ShowOwnedPopups]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-showownedpopups
func (hWnd HWND) ShowOwnedPopups(show bool) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_ShowOwnedPopups, "ShowOwnedPopups"),
		uintptr(hWnd),
		utl.BoolToUintptr(show))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_ShowOwnedPopups *syscall.Proc

// [ShowScrollBar] function.
//
// [ShowScrollBar]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-showscrollbar
func (hWnd HWND) ShowScrollBar(bar co.SBB, show bool) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_ShowScrollBar, "ShowScrollBar"),
		uintptr(hWnd),
		uintptr(bar),
		utl.BoolToUintptr(show))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_ShowScrollBar *syscall.Proc

// [ShowWindow] function.
//
// [ShowWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-showwindow
func (hWnd HWND) ShowWindow(cmdShow co.SW) bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ShowWindow, "ShowWindow"),
		uintptr(hWnd),
		uintptr(cmdShow))
	return ret != 0
}

var _user_ShowWindow *syscall.Proc

// [ShowWindowAsync] function.
//
// [ShowWindowAsync]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-showwindowasync
func (hWnd HWND) ShowWindowAsync(cmdShow co.SW) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ShowWindowAsync, "ShowWindowAsync"),
		uintptr(hWnd),
		uintptr(cmdShow))
	return utl.ZeroAsAnySysError(ret)
}

var _user_ShowWindowAsync *syscall.Proc

// [ShutdownBlockReasonCreate] function.
//
// [ShutdownBlockReasonCreate]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-shutdownblockreasoncreate
func (hWnd HWND) ShutdownBlockReasonCreate(reason string) error {
	var wReason wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_ShutdownBlockReasonCreate, "ShutdownBlockReasonCreate"),
		uintptr(hWnd),
		uintptr(wReason.AllowEmpty(reason)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_ShutdownBlockReasonCreate *syscall.Proc

// [ShutdownBlockReasonDestroy] function.
//
// [ShutdownBlockReasonDestroy]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-shutdownblockreasondestroy
func (hWnd HWND) ShutdownBlockReasonDestroy() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_ShutdownBlockReasonDestroy, "ShutdownBlockReasonDestroy"),
		uintptr(hWnd))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_ShutdownBlockReasonDestroy *syscall.Proc

// [ShutdownBlockReasonQuery] function.
//
// [ShutdownBlockReasonQuery]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-shutdownblockreasonquery
func (hWnd HWND) ShutdownBlockReasonQuery() (string, error) {
	var bufSz uint32
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_ShutdownBlockReasonQuery, "ShutdownBlockReasonQuery"),
		uintptr(hWnd),
		0,
		uintptr(unsafe.Pointer(&bufSz)))
	if ret == 0 {
		return "", co.ERROR(err)
	}

	var wBuf wstr.BufDecoder
	wBuf.Alloc(int(bufSz))

	ret, _, err = syscall.SyscallN(
		dll.User.Load(&_user_ShutdownBlockReasonQuery, "ShutdownBlockReasonQuery"),
		uintptr(hWnd),
		uintptr(wBuf.Ptr()),
		uintptr(unsafe.Pointer(&bufSz)))
	if ret == 0 {
		return "", co.ERROR(err)
	}
	return wBuf.String(), nil
}

var _user_ShutdownBlockReasonQuery *syscall.Proc

// Calls [HWND.GetWindowLongPtr] to retrieve the window style.
func (hWnd HWND) Style() (co.WS, error) {
	style, err := hWnd.GetWindowLongPtr(co.GWLP_STYLE)
	return co.WS(style), err
}

// [TranslateAccelerator] function.
//
// [TranslateAccelerator]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-translateacceleratorw
func (hWnd HWND) TranslateAccelerator(hAccel HACCEL, pMsg *MSG) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_TranslateAcceleratorW, "TranslateAcceleratorW"),
		uintptr(hWnd),
		uintptr(hAccel),
		uintptr(unsafe.Pointer(pMsg)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_TranslateAcceleratorW *syscall.Proc

// [UpdateWindow] function.
//
// [UpdateWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-updatewindow
func (hWnd HWND) UpdateWindow() bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_UpdateWindow, "UpdateWindow"),
		uintptr(hWnd))
	return ret != 0
}

var _user_UpdateWindow *syscall.Proc

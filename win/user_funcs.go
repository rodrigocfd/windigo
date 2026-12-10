//go:build windows

package win

import (
	"syscall"
	"time"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/internal/dll"
	"github.com/rodrigocfd/windigo/internal/utl"
	"github.com/rodrigocfd/windigo/wstr"
)

// [AdjustWindowRectEx] function.
//
// [AdjustWindowRectEx]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-adjustwindowrectex
func AdjustWindowRectEx(pRc *RECT, style co.WS, hasMenu bool, exStyle co.WS_EX) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_AdjustWindowRectEx, "AdjustWindowRectEx"),
		uintptr(unsafe.Pointer(pRc)),
		uintptr(style),
		utl.BoolToUintptr(hasMenu),
		uintptr(exStyle))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_AdjustWindowRectEx *syscall.Proc

// [AdjustWindowRectExForDpi] function.
//
// [AdjustWindowRectExForDpi]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-adjustwindowrectexfordpi
func AdjustWindowRectExForDpi(pRc *RECT, style co.WS, hasMenu bool, exStyle co.WS_EX, dpi int) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_AdjustWindowRectExForDpi, "AdjustWindowRectExForDpi"),
		uintptr(unsafe.Pointer(pRc)),
		uintptr(style),
		utl.BoolToUintptr(hasMenu),
		uintptr(exStyle),
		uintptr(uint32(dpi)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_AdjustWindowRectExForDpi *syscall.Proc

// [AllowSetForegroundWindow] function.
//
// [AllowSetForegroundWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-allowsetforegroundwindow
func AllowSetForegroundWindow(processId uint32) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_AllowSetForegroundWindow, "AllowSetForegroundWindow"),
		uintptr(processId))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_AllowSetForegroundWindow *syscall.Proc

// [AnyPopup] function.
//
// [AnyPopup]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-anypopup
func AnyPopup() bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_AnyPopup, "AnyPopup"))
	return ret != 0
}

var _user_AnyPopup *syscall.Proc

// [BroadcastSystemMessage] function.
//
// [BroadcastSystemMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-broadcastsystemmessagew
func BroadcastSystemMessage(
	flags co.BSF,
	recipients co.BSM,
	msg co.WM,
	wParam WPARAM,
	lParam LPARAM,
) (broadcastSuccessful bool, receivers co.BSM, wErr error) {
	receivers = recipients
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_BroadcastSystemMessageW, "BroadcastSystemMessageW"),
		uintptr(flags),
		uintptr(unsafe.Pointer(&receivers)),
		uintptr(msg),
		uintptr(wParam),
		uintptr(lParam))

	broadcastSuccessful = int(ret) > 1
	if ret == 0 {
		wErr = co.ERROR(err)
	}
	return
}

var _user_BroadcastSystemMessageW *syscall.Proc

// [CallMsgFilter] function.
//
// [CallMsgFilter]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-callmsgfilterw
func CallMsgFilter(pMsg *MSG, code int32) bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_CallMsgFilterW, "CallMsgFilterW"),
		uintptr(unsafe.Pointer(pMsg)),
		uintptr(code))
	return ret != 0
}

var _user_CallMsgFilterW *syscall.Proc

// [CallNextHookEx] function.
//
// [CallNextHookEx]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-callnexthookex
func CallNextHookEx(nCode int32, wParam WPARAM, lParam LPARAM) uintptr {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_CallNextHookEx, "CallNextHookEx"),
		0,
		uintptr(nCode),
		uintptr(wParam),
		uintptr(lParam))
	return ret
}

var _user_CallNextHookEx *syscall.Proc

// [CallWindowProc] function.
//
// [CallWindowProc]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-callwindowprocw
func CallWindowProc(prevWndFunc uintptr, hWnd HWND, msg co.WM, wParam WPARAM, lParam LPARAM) uintptr {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_CallWindowProcW, "CallWindowProcW"),
		prevWndFunc,
		uintptr(hWnd),
		uintptr(msg),
		uintptr(wParam),
		uintptr(lParam))
	return ret
}

var _user_CallWindowProcW *syscall.Proc

// [ChangeDisplaySettingsExW] function.
//
// [ChangeDisplaySettingsExW]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-changedisplaysettingsexw
func ChangeDisplaySettingsExW(
	deviceName string,
	pDevMode *DEVMODE,
	flags co.CDS,
	pVideoParms *VIDEOPARAMETERS,
) co.DISP_CHANGE {
	var wDeviceName wstr.BufEncoder
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ChangeDisplaySettingsExW, "ChangeDisplaySettingsExW"),
		uintptr(wDeviceName.EmptyIsNil(deviceName)),
		uintptr(unsafe.Pointer(pDevMode)),
		0,
		uintptr(flags),
		uintptr(unsafe.Pointer(pVideoParms)))
	return co.DISP_CHANGE(int32(ret))
}

var _user_ChangeDisplaySettingsExW *syscall.Proc

// [ClipCursor] function.
//
// [ClipCursor]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-clipcursor
func ClipCursor(pRc *RECT) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_ClipCursor, "ClipCursor"),
		uintptr(unsafe.Pointer(pRc)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_ClipCursor *syscall.Proc

// [DestroyCaret] function.
//
// [DestroyCaret]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-destroycarret
func DestroyCaret() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_DestroyCaret, "DestroyCaret"))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_DestroyCaret *syscall.Proc

// [DispatchMessage] function.
//
// [DispatchMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-dispatchmessage
func DispatchMessage(pMsg *MSG) uintptr {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_DispatchMessageW, "DispatchMessageW"),
		uintptr(unsafe.Pointer(pMsg)))
	return ret
}

var _user_DispatchMessageW *syscall.Proc

// [EndMenu] function.
//
// [EndMenu]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-endmenu
func EndMenu() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_EndMenu, "EndMenu"))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_EndMenu *syscall.Proc

// [EnumDisplayDevices] function.
//
// Example:
//
//	devices := win.EnumDisplayDevices("", co.EDD_GET_DEVICE_INTERFACE_NAME)
//	for _, device := devices {
//		println(device.DeviceName(), device.DeviceString())
//	}
//
// [EnumDisplayDevices]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-enumdisplaydevicesw
func EnumDisplayDevices(device string, flags co.EDD) []DISPLAY_DEVICE {
	var wDevice wstr.BufEncoder
	devices := make([]DISPLAY_DEVICE, 0) // to be returned
	var devNum uint32

	var dide DISPLAY_DEVICE // buffer to receive each iteration
	dide.SetCb()

	for {
		// Ignore errors: only fails with devNum out-of-bounds, which never happens here.
		ret, _, _ := syscall.SyscallN(
			dll.User.Load(&_user_EnumDisplayDevicesW, "EnumDisplayDevicesW"),
			uintptr(wDevice.EmptyIsNil(device)),
			uintptr(devNum),
			uintptr(unsafe.Pointer(&dide)),
			uintptr(flags))
		if ret == 0 {
			break
		}
		devices = append(devices, dide)
		devNum++
	}
	return devices
}

var _user_EnumDisplayDevicesW *syscall.Proc

// [EnumDisplaySettings] function.
//
// If modeOut is co.ENUM_SETTINGS_ALL, the function will iterate over all modes
// and return them all.
//
// [EnumDisplaySettings]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-enumdisplaysettingsw
func EnumDisplaySettings(deviceName string, modeOut co.ENUM_SETTINGS) []DEVMODE {
	var wDeviceName wstr.BufEncoder
	modes := make([]DEVMODE, 0) // to be returned
	var modeNum uint32

	var dm DEVMODE // buffer to receive each iteration
	dm.SetDmSize()

	for {
		if modeOut == co.ENUM_SETTINGS_CURRENT || modeOut == co.ENUM_SETTINGS_REGISTRY {
			modeNum = uint32(modeOut)
		}

		// Ignore errors: only fails with modeNum out-of-bounds, which never happens here.
		ret, _, _ := syscall.SyscallN(
			dll.User.Load(&_user_EnumDisplaySettingsW, "EnumDisplaySettingsW"),
			uintptr(wDeviceName.EmptyIsNil(deviceName)),
			uintptr(modeNum),
			uintptr(unsafe.Pointer(&dm)))
		if ret == 0 {
			break
		}
		modes = append(modes, dm)

		if modeOut == co.ENUM_SETTINGS_CURRENT || modeOut == co.ENUM_SETTINGS_REGISTRY {
			break
		}

		modeNum++
	}
	return modes
}

var _user_EnumDisplaySettingsW *syscall.Proc

// [EnumDisplaySettingsEx] function.
//
// If modeOut is co.ENUM_SETTINGS_ALL, the function will iterate over all modes
// and return them all.
//
// [EnumDisplaySettingsEx]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-enumdisplaysettingsexw
func EnumDisplaySettingsEx(deviceName string, modeOut co.ENUM_SETTINGS, flags co.EDS) []DEVMODE {
	var wDeviceName wstr.BufEncoder
	modes := make([]DEVMODE, 0) // to be returned
	var modeNum uint32

	var dm DEVMODE // buffer to receive each iteration
	dm.SetDmSize()

	for {
		if modeOut == co.ENUM_SETTINGS_CURRENT || modeOut == co.ENUM_SETTINGS_REGISTRY {
			modeNum = uint32(modeOut)
		}

		// Ignore errors: only fails with modeNum out-of-bounds, which never happens here.
		ret, _, _ := syscall.SyscallN(
			dll.User.Load(&_user_EnumDisplaySettingsExW, "EnumDisplaySettingsExW"),
			uintptr(wDeviceName.EmptyIsNil(deviceName)),
			uintptr(modeNum),
			uintptr(unsafe.Pointer(&dm)),
			uintptr(flags))
		if ret == 0 {
			break
		}
		modes = append(modes, dm)

		if modeOut == co.ENUM_SETTINGS_CURRENT || modeOut == co.ENUM_SETTINGS_REGISTRY {
			break
		}

		modeNum++
	}
	return modes
}

var _user_EnumDisplaySettingsExW *syscall.Proc

// [EnumThreadWindows] function.
//
// [EnumThreadWindows]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-enumthreadwindows
func EnumThreadWindows(threadId uint32) []HWND {
	pPack := &callbackPack_EnumThreadWindows{
		arr: make([]HWND, 0),
	}

	_, _, _ = syscall.SyscallN(
		dll.User.Load(&_user_EnumThreadWindows, "EnumThreadWindows"),
		callbackGet_EnumThreadWindows(),
		uintptr(unsafe.Pointer(pPack)))
	return pPack.arr
}

var _user_EnumThreadWindows *syscall.Proc

type callbackPack_EnumThreadWindows struct{ arr []HWND }

var callback_EnumThreadWindows uintptr

func callbackGet_EnumThreadWindows() uintptr {
	if callback_EnumThreadWindows == 0 {
		callback_EnumThreadWindows = syscall.NewCallback(
			func(hWnd HWND, lParam LPARAM) uintptr {
				pPack := (*callbackPack_EnumThreadWindows)(unsafe.Pointer(lParam))
				pPack.arr = append(pPack.arr, hWnd)
				return 1
			},
		)
	}
	return callback_EnumThreadWindows
}

// [EnumWindows] function.
//
// [EnumWindows]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-enumwindows
func EnumWindows() []HWND {
	pPack := &callbackPack_EnumWindows{
		arr: make([]HWND, 0),
	}

	_, _, _ = syscall.SyscallN(
		dll.User.Load(&_user_EnumWindows, "EnumWindows"),
		callbackGet_EnumWindows(),
		uintptr(unsafe.Pointer(pPack)))
	return pPack.arr
}

var _user_EnumWindows *syscall.Proc

type callbackPack_EnumWindows struct{ arr []HWND }

var callback_EnumWindows uintptr

func callbackGet_EnumWindows() uintptr {
	if callback_EnumWindows == 0 {
		callback_EnumWindows = syscall.NewCallback(
			func(hWnd HWND, lParam LPARAM) uintptr {
				pPack := (*callbackPack_EnumWindows)(unsafe.Pointer(lParam))
				pPack.arr = append(pPack.arr, hWnd)
				return 1
			},
		)
	}
	return callback_EnumWindows
}

// [ExitWindowsEx] function.
//
// [ExitWindowsEx]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-exitwindowsex
func ExitWindowsEx(flags co.EXW, reason co.SHTDN) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_ExitWindowsEx, "ExitWindowsEx"),
		uintptr(flags),
		uintptr(reason))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_ExitWindowsEx *syscall.Proc

// [FlashWindowEx] function.
//
// [FlashWindowEx]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-flashwindowex
func FlashWindowEx(pFwi *FLASHWINFO) bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_FlashWindowEx, "FlashWindowEx"),
		uintptr(unsafe.Pointer(pFwi)))
	return ret != 0
}

var _user_FlashWindowEx *syscall.Proc

// [GetAsyncKeyState] function.
//
// [GetAsyncKeyState]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getasynckeystate
func GetAsyncKeyState(virtKeyCode co.VK) uint16 {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetAsyncKeyState, "GetAsyncKeyState"),
		uintptr(virtKeyCode))
	return uint16(ret)
}

var _user_GetAsyncKeyState *syscall.Proc

// [GetCaretPos] function.
//
// [GetCaretPos]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getcaretpos
func GetCaretPos() (RECT, error) {
	var rc RECT
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetCaretPos, "GetCaretPos"),
		uintptr(unsafe.Pointer(&rc)))
	if ret == 0 {
		return RECT{}, co.ERROR(err)
	}
	return rc, nil
}

var _user_GetCaretPos *syscall.Proc

// [GetClipCursor] function.
//
// [GetClipCursor]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getclipcursor
func GetClipCursor() (RECT, error) {
	var rc RECT
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetClipCursor, "GetClipCursor"),
		uintptr(unsafe.Pointer(&rc)))
	if ret == 0 {
		return RECT{}, co.ERROR(err)
	}
	return rc, nil
}

var _user_GetClipCursor *syscall.Proc

// [GetCursorInfo] function.
//
// [GetCursorInfo]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getcursorinfo
func GetCursorInfo() (CURSORINFO, error) {
	var ci CURSORINFO
	ci.SetCbSize()

	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetCursorInfo, "GetCursorInfo"),
		uintptr(unsafe.Pointer(&ci)))
	if ret == 0 {
		return CURSORINFO{}, co.ERROR(err)
	}
	return ci, nil
}

var _user_GetCursorInfo *syscall.Proc

// [GetCursorPos] function.
//
// [GetCursorPos]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getcursorpos
func GetCursorPos() (POINT, error) {
	var pt POINT
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetCursorPos, "GetCursorPos"),
		uintptr(unsafe.Pointer(&pt)))
	if ret == 0 {
		return POINT{}, co.ERROR(err)
	}
	return pt, nil
}

var _user_GetCursorPos *syscall.Proc

// [GetDialogBaseUnits] function.
//
// [GetDialogBaseUnits]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getdialogbaseunits
func GetDialogBaseUnits() (horz, vert uint16) {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetDialogBaseUnits, "GetDialogBaseUnits"))
	horz, vert = LOWORD(uint32(ret)), HIWORD(uint32(ret))
	return
}

var _user_GetDialogBaseUnits *syscall.Proc

// [GetDpiForSystem] function.
//
// [GetDpiForSystem]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getdpiforsystem
func GetDpiForSystem() int {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetDpiForSystem, "GetDpiForSystem"))
	return int(uint32(ret))
}

var _user_GetDpiForSystem *syscall.Proc

// [GetDpiFromDpiAwarenessContext] function.
//
// [GetDpiFromDpiAwarenessContext]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getdpifromdpiawarenesscontext
func GetDpiFromDpiAwarenessContext(value co.DPI_AWARENESS_CONTEXT) int {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetDpiFromDpiAwarenessContext, "GetDpiFromDpiAwarenessContext"),
		uintptr(value))
	return int(uint32(ret))
}

var _user_GetDpiFromDpiAwarenessContext *syscall.Proc

// [GetGUIThreadInfo] function.
//
// [GetGUIThreadInfo]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getguithreadinfo
func GetGUIThreadInfo(thread_id uint32) (GUITHREADINFO, error) {
	var info GUITHREADINFO
	info.SetCbSize()

	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetGUIThreadInfo, "GetGUIThreadInfo"),
		uintptr(thread_id),
		uintptr(unsafe.Pointer(&info)))
	if ret == 0 {
		return GUITHREADINFO{}, co.ERROR(err)
	}
	return info, nil
}

var _user_GetGUIThreadInfo *syscall.Proc

// [GetInputState] function.
//
// [GetInputState]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getinputstate
func GetInputState() bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetInputState, "GetInputState"))
	return ret != 0
}

var _user_GetInputState *syscall.Proc

// [GetKeyState] function.
//
// [GetKeyState]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getkeystate
func GetKeyState(virtKey co.VK) (isDown, isToggled bool) {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetKeyState, "GetKeyState"),
		uintptr(virtKey))
	return (ret & 0x8000) != 0, (ret & 0x0001) != 0
}

var _user_GetKeyState *syscall.Proc

// [GetMessage] function.
//
// [GetMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getmessagew
func GetMessage(pMsg *MSG, hWnd HWND, msgFilterMin, msgFilterMax co.WM) (int, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetMessageW, "GetMessageW"),
		uintptr(unsafe.Pointer(pMsg)),
		uintptr(hWnd),
		uintptr(msgFilterMin),
		uintptr(msgFilterMax))
	if int32(ret) == -1 {
		return 0, co.ERROR(err)
	}
	return int(int32(ret)), nil
}

var _user_GetMessageW *syscall.Proc

// [GetMessageExtraInfo] function.
//
// [GetMessageExtraInfo]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getmessageextrainfo
func GetMessageExtraInfo() LPARAM {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetMessageExtraInfo, "GetMessageExtraInfo"))
	return LPARAM(ret)
}

var _user_GetMessageExtraInfo *syscall.Proc

// [GetMessagePos] function.
//
// [GetMessagePos]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getmessagepos
func GetMessagePos() POINT {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetMessagePos, "GetMessagePos"))
	return POINT{
		X: int32(LOWORD(uint32(ret))),
		Y: int32(HIWORD(uint32(ret))),
	}
}

var _user_GetMessagePos *syscall.Proc

// [GetMessageTime] function.
//
// [GetMessageTime]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getmessagetime
func GetMessageTime() time.Duration {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetMessageTime, "GetMessageTime"))
	return time.Duration(ret * uintptr(time.Millisecond))
}

var _user_GetMessageTime *syscall.Proc

// [GetPhysicalCursorPos] function.
//
// [GetPhysicalCursorPos]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getphysicalcursorpos
func GetPhysicalCursorPos() (POINT, error) {
	var pt POINT
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetPhysicalCursorPos, "GetPhysicalCursorPos"),
		uintptr(unsafe.Pointer(&pt)))
	if ret == 0 {
		return POINT{}, co.ERROR(err)
	}
	return pt, nil
}

var _user_GetPhysicalCursorPos *syscall.Proc

// [GetProcessDefaultLayout] function.
//
// [GetProcessDefaultLayout]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getprocessdefaultlayout
func GetProcessDefaultLayout() (co.LAYOUT, error) {
	var defaultLayout co.LAYOUT
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_GetProcessDefaultLayout, "GetProcessDefaultLayout"),
		uintptr(unsafe.Pointer(&defaultLayout)))
	if ret == 0 {
		return co.LAYOUT(0), co.ERROR(err)
	}
	return defaultLayout, nil
}

var _user_GetProcessDefaultLayout *syscall.Proc

// [GetQueueStatus] function.
//
// [GetQueueStatus]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getqueuestatus
func GetQueueStatus(flags co.QS) (currentlyInQueue, addedToQueue co.QS) {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetQueueStatus, "GetQueueStatus"),
		uintptr(flags))
	currentlyInQueue = co.QS(HIWORD(uint32(ret)))
	addedToQueue = co.QS(LOWORD(uint32(ret)))
	return
}

var _user_GetQueueStatus *syscall.Proc

// [GetSysColor] function.
//
// [GetSysColor]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getsyscolor
func GetSysColor(index co.COLOR) COLORREF {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetSysColor, "GetSysColor"),
		uintptr(index))
	return COLORREF(ret)
}

var _user_GetSysColor *syscall.Proc

// [GetSystemMetrics] function.
//
// [GetSystemMetrics]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getsystemmetrics
func GetSystemMetrics(index co.SM) int32 {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetSystemMetrics, "GetSystemMetrics"),
		uintptr(index))
	return int32(ret)
}

var _user_GetSystemMetrics *syscall.Proc

// [GetSystemMetricsForDpi] function.
//
// [GetSystemMetricsForDpi]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getsystemmetricsfordpi
func GetSystemMetricsForDpi(index co.SM) int32 {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetSystemMetricsForDpi, "GetSystemMetricsForDpi"),
		uintptr(index))
	return int32(ret)
}

var _user_GetSystemMetricsForDpi *syscall.Proc

// [GetThreadDpiAwarenessContext] function.
//
// [GetThreadDpiAwarenessContext]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getthreaddpiawarenesscontext
func GetThreadDpiAwarenessContext() co.DPI_AWARENESS_CONTEXT {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetThreadDpiAwarenessContext, "GetThreadDpiAwarenessContext"))
	return co.DPI_AWARENESS_CONTEXT(ret)
}

var _user_GetThreadDpiAwarenessContext *syscall.Proc

// [GetThreadDpiHostingBehavior] function.
//
// [GetThreadDpiHostingBehavior]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getthreaddpihostingbehavior
func GetThreadDpiHostingBehavior() co.DPI_HOSTING_BEHAVIOR {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_GetThreadDpiHostingBehavior, "GetThreadDpiHostingBehavior"))
	return co.DPI_HOSTING_BEHAVIOR(ret)
}

var _user_GetThreadDpiHostingBehavior *syscall.Proc

// [InflateRect] function.
//
// [InflateRect]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-inflaterect
func InflateRect(pRc *RECT, dx, dy int) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_InflateRect, "InflateRect"),
		uintptr(unsafe.Pointer(pRc)),
		uintptr(dx),
		uintptr(dy))
	return utl.ZeroAsAnySysError(ret)
}

var _user_InflateRect *syscall.Proc

// [InSendMessage] function.
//
// [InSendMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-insendmessage
func InSendMessage() bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_InSendMessage, "InSendMessage"))
	return ret != 0
}

var _user_InSendMessage *syscall.Proc

// [InSendMessageEx] function.
//
// [InSendMessageEx]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-insendmessageex
func InSendMessageEx() co.ISMEX {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_InSendMessageEx, "InSendMessageEx"))
	return co.ISMEX(ret)
}

var _user_InSendMessageEx *syscall.Proc

// [IsGUIThread] function.
//
// [IsGUIThread]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-isguithread
func IsGUIThread(convertToGuiThread bool) (bool, error) {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_IsGUIThread, "IsGUIThread"),
		utl.BoolToUintptr(convertToGuiThread))
	if convertToGuiThread && co.ERROR(ret) == co.ERROR_NOT_ENOUGH_MEMORY {
		return false, co.ERROR_NOT_ENOUGH_MEMORY
	}
	return ret != 0, nil
}

var _user_IsGUIThread *syscall.Proc

// [IsProcessDPIAware] function.
//
// [IsProcessDPIAware]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-isprocessdpiaware
func IsProcessDPIAware() bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_IsProcessDPIAware, "IsProcessDPIAware"))
	return ret != 0
}

var _user_IsProcessDPIAware *syscall.Proc

// [LockSetForegroundWindow] function.
//
// [LockSetForegroundWindow]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-locksetforegroundwindow
func LockSetForegroundWindow(lockCode co.LSFW) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_LockSetForegroundWindow, "LockSetForegroundWindow"),
		uintptr(lockCode))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_LockSetForegroundWindow *syscall.Proc

// [LockWorkStation] function.
//
// [LockWorkStation]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-lockworkstation
func LockWorkStation() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_LockWorkStation, "LockWorkStation"))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_LockWorkStation *syscall.Proc

// [MapVirtualKey] function.
//
// [MapVirtualKey]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-mapvirtualkeyw
func MapVirtualKey(code co.VK, mapType co.MAPVK) uint32 {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_MapVirtualKeyW, "MapVirtualKeyW"),
		uintptr(uint32(code)),
		uintptr(mapType))
	return uint32(ret)
}

var _user_MapVirtualKeyW *syscall.Proc

// [MsgWaitForMultipleObjects] function.
//
// [MsgWaitForMultipleObjects]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-msgwaitformultipleobjects
func MsgWaitForMultipleObjects(
	handles []HANDLE,
	waitAll bool,
	timeout Timeout,
	wakeMask co.QS,
) (co.WAIT, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_MsgWaitForMultipleObjects, "MsgWaitForMultipleObjects"),
		uintptr(uint32(len(handles))),
		uintptr(unsafe.Pointer(&handles[0])),
		utl.BoolToUintptr(waitAll),
		uintptr(timeout.raw()),
		uintptr(wakeMask))
	if co.WAIT(ret) == co.WAIT_FAILED {
		return co.WAIT_FAILED, co.ERROR(err)
	}
	return co.WAIT(ret), nil
}

var _user_MsgWaitForMultipleObjects *syscall.Proc

// [OffsetRect] function.
//
// [OffsetRect]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-offsetrect
func OffsetRect(pRc *RECT, dx, dy int) error {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_OffsetRect, "OffsetRect"),
		uintptr(unsafe.Pointer(pRc)),
		uintptr(dx),
		uintptr(dy))
	return utl.ZeroAsAnySysError(ret)
}

var _user_OffsetRect *syscall.Proc

// [PeekMessage] function.
//
// [PeekMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-peekmessagew
func PeekMessage(pMsg *MSG, hWnd HWND, msgFilterMin, msgFilterMax co.WM, removeMsg co.PM) bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_PeekMessageW, "PeekMessageW"),
		uintptr(unsafe.Pointer(pMsg)),
		uintptr(hWnd),
		uintptr(msgFilterMin),
		uintptr(msgFilterMax),
		uintptr(removeMsg))
	return ret != 0
}

var _user_PeekMessageW *syscall.Proc

// [PostQuitMessage] function.
//
// [PostQuitMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-postquitmessage
func PostQuitMessage(exitCode int) {
	_, _, _ = syscall.SyscallN(
		dll.User.Load(&_user_PostQuitMessage, "PostQuitMessage"),
		uintptr(exitCode))
}

var _user_PostQuitMessage *syscall.Proc

// [PostThreadMessage] function.
//
// [PostThreadMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-postthreadmessagew
func PostThreadMessage(idThread uint32, msg co.WM, wParam WPARAM, lParam LPARAM) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_PostThreadMessageW, "PostThreadMessageW"),
		uintptr(idThread),
		uintptr(msg),
		uintptr(wParam),
		uintptr(lParam))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_PostThreadMessageW *syscall.Proc

// [PtInRect] function.
//
// [PtInRect]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-ptinrect
func PtInRect(rc RECT, pt POINT) bool {
	args := append([]uintptr{uintptr(unsafe.Pointer(&rc))}, pt.syscallArgs()...)
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_PtInRect, "PtInRect"),
		args...)
	return ret != 0
}

var _user_PtInRect *syscall.Proc

// [RegisterClassEx] function.
//
// [RegisterClassEx]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-registerclassexw
func RegisterClassEx(pWcx *WNDCLASSEX) (ATOM, error) {
	pWcx.SetCbSize() // safety
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_RegisterClassExW, "RegisterClassExW"),
		uintptr(unsafe.Pointer(pWcx)))

	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return ATOM(0), wErr
	} else {
		return ATOM(ret), nil
	}
}

var _user_RegisterClassExW *syscall.Proc

// [RegisterClipboardFormat] function.
//
// [RegisterClipboardFormat]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-registerclipboardformatw
func RegisterClipboardFormat(name string) (co.CF, error) {
	var wName wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_RegisterClipboardFormatW, "RegisterClipboardFormatW"),
		uintptr(wName.AllowEmpty(name)))
	if ret == 0 {
		return co.CF(0), co.ERROR(err)
	}
	return co.CF(ret), nil
}

var _user_RegisterClipboardFormatW *syscall.Proc

// [RegisterWindowMessage] function.
//
// [RegisterWindowMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-registerwindowmessagew
func RegisterWindowMessage(message string) (co.WM, error) {
	var wMessage wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_RegisterWindowMessageW, "RegisterWindowMessageW"),
		uintptr(wMessage.EmptyIsNil(message)))

	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return co.WM(0), wErr
	} else {
		return co.WM(ret), nil
	}
}

var _user_RegisterWindowMessageW *syscall.Proc

// [ReleaseCapture] function.
//
// Paired with [HWND.SetCapture].
//
// [ReleaseCapture]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-releasecapture
func ReleaseCapture() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_ReleaseCapture, "ReleaseCapture"))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_ReleaseCapture *syscall.Proc

// [ReplyMessage] function.
//
// [ReplyMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-replymessage
func ReplyMessage(result uintptr) bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ReplyMessage, "ReplyMessage"),
		result)
	return ret != 0
}

var _user_ReplyMessage *syscall.Proc

// [SendInput] function.
//
// [SendInput]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendinput
func SendInput(inputs []INPUT) (int, error) {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SendInput, "SendInput"),
		uintptr(uint32(len(inputs))),
		uintptr(unsafe.Pointer(&inputs[0])),
		uintptr(uint32(unsafe.Sizeof(INPUT{}))))

	if wErr := co.ERROR(err); wErr != co.ERROR_SUCCESS {
		return 0, wErr
	}
	return int(uint32(ret)), nil
}

var _user_SendInput *syscall.Proc

// [SetCaretPos] function.
//
// [SetCaretPos]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setcaretpos
func SetCaretPos(x, y int) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetCaretPos, "SetCaretPos"),
		uintptr(x),
		uintptr(y))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SetCaretPos *syscall.Proc

// [SetCursorPos] function.
//
// [SetCursorPos]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setcursorpos
func SetCursorPos(x, y int) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetCursorPos, "SetCursorPos"),
		uintptr(x),
		uintptr(y))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SetCursorPos *syscall.Proc

// [SetMessageExtraInfo] function.
//
// [SetMessageExtraInfo]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setmessageextrainfo
func SetMessageExtraInfo(lp LPARAM) LPARAM {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_SetMessageExtraInfo, "SetMessageExtraInfo"),
		uintptr(lp))
	return LPARAM(ret)
}

var _user_SetMessageExtraInfo *syscall.Proc

// [SetProcessDefaultLayout] function.
//
// [SetProcessDefaultLayout]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setprocessdefaultlayout
func SetProcessDefaultLayout(layout co.LAYOUT) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetProcessDefaultLayout, "SetProcessDefaultLayout"),
		uintptr(layout))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SetProcessDefaultLayout *syscall.Proc

// [SetProcessDPIAware] function.
//
// [SetProcessDPIAware]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setprocessdpiaware
func SetProcessDPIAware() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetProcessDPIAware, "SetProcessDPIAware"))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SetProcessDPIAware *syscall.Proc

// [SetProcessDpiAwarenessContext] function.
//
// [SetProcessDpiAwarenessContext]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setprocessdpiawarenesscontext
func SetProcessDpiAwarenessContext(value co.DPI_AWARENESS_CONTEXT) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SetProcessDpiAwarenessContext, "SetProcessDpiAwarenessContext"),
		uintptr(value))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SetProcessDpiAwarenessContext *syscall.Proc

// [ShowCursor] function.
//
// [ShowCursor]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-showcursor
func ShowCursor(show bool) int {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_ShowCursor, "ShowCursor"),
		utl.BoolToUintptr(show))
	return int(ret)
}

var _user_ShowCursor *syscall.Proc

// [SoundSentry] function.
//
// [SoundSentry]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-soundsentry
func SoundSentry() bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_SoundSentry, "SoundSentry"))
	return ret != 0
}

var _user_SoundSentry *syscall.Proc

// [SystemParametersInfo] function.
//
// [SystemParametersInfo]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-systemparametersinfow
func SystemParametersInfo(
	uiAction co.SPI,
	uiParam uint32,
	pvParam unsafe.Pointer,
	fWinIni co.SPIF,
) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_SystemParametersInfoW, "SystemParametersInfoW"),
		uintptr(uiAction),
		uintptr(uiParam),
		uintptr(pvParam),
		uintptr(fWinIni))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_SystemParametersInfoW *syscall.Proc

// [TrackMouseEvent] function.
//
// [TrackMouseEvent]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-trackmouseevent
func TrackMouseEvent(pEventTrack *TRACKMOUSEEVENT) error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_TrackMouseEvent, "TrackMouseEvent"),
		uintptr(unsafe.Pointer(pEventTrack)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_TrackMouseEvent *syscall.Proc

// [TranslateMessage] function.
//
// [TranslateMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-translatemessage
func TranslateMessage(pMsg *MSG) bool {
	ret, _, _ := syscall.SyscallN(
		dll.User.Load(&_user_TranslateMessage, "TranslateMessage"),
		uintptr(unsafe.Pointer(pMsg)))
	return ret != 0
}

var _user_TranslateMessage *syscall.Proc

// [UnregisterClass] function.
//
// Paired with [RegisterClassEx].
//
// [UnregisterClass]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-unregisterclassw
func UnregisterClass(className ClassName, hInst HINSTANCE) error {
	var wClassName wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_UnregisterClassW, "UnregisterClassW"),
		className.raw(&wClassName),
		uintptr(hInst))
	if wErr := co.ERROR(err); ret == 0 && wErr != co.ERROR_SUCCESS {
		return wErr
	} else {
		return nil
	}
}

var _user_UnregisterClassW *syscall.Proc

// [WaitMessage] function.
//
// [WaitMessage]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-waitmessage
func WaitMessage() error {
	ret, _, err := syscall.SyscallN(
		dll.User.Load(&_user_WaitMessage, "WaitMessage"))
	return utl.ZeroAsGetLastError(ret, err)
}

var _user_WaitMessage *syscall.Proc

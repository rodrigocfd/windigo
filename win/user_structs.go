//go:build windows

package win

import (
	"time"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/internal/utl"
	"github.com/rodrigocfd/windigo/wstr"
)

// [ACCEL] struct, with C memory layout.
//
// [ACCEL]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-accel
type ACCEL struct {
	FVirt co.ACCELF // Modifiers.
	Key   co.VK     // Virtual key code.
	Cmd   uint16    // LOWORD(wParam) value.
}

// [CHANGEFILTERSTRUCT] struct, with C memory layout.
//
// ⚠️ You must call [CURSORINFO.SetCbSize] to initialize the struct.
//
// Example:
//
//	var cfs win.CHANGEFILTERSTRUCT
//	cfs.SetCbSize()
//
// [CHANGEFILTERSTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-changefilterstruct
type CHANGEFILTERSTRUCT struct {
	cbSize    uint32
	ExtStatus co.MSGFLTINFO
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (cfs *CHANGEFILTERSTRUCT) SetCbSize() {
	cfs.cbSize = uint32(unsafe.Sizeof(*cfs))
}

// [COMPAREITEMSTRUCT] struct, with C memory layout.
//
// [COMPAREITEMSTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-compareitemstruct
type COMPAREITEMSTRUCT struct {
	CtlType    co.ODT_C
	CtlID      uint32
	HwndItem   HWND
	ItemID1    uint32
	ItemData1  uintptr // ULONG_PTR
	ItemID2    uint32
	ItemData2  uintptr // ULONG_PTR
	DwLocaleId uint32
}

// [COPYDATASTRUCT] struct, with C memory layout.
//
// [COPYDATASTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-copydatastruct
type COPYDATASTRUCT struct {
	DwData uintptr // ULONG_PTR
	CbData uint32
	LpData uintptr // PVOID
}

// [CREATESTRUCT] struct, with C memory layout.
//
// [CREATESTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-createstructw
type CREATESTRUCT struct {
	LpCreateParams uintptr // LPVOID
	HInstance      HINSTANCE
	HMenu          HMENU
	HwndParent     HWND
	Cy, Cx         int32
	Y, X           int32
	Style          co.WS
	LpszName       *uint16 // Convert to/from string with [wstr.DecodePtr] and [wstr.EncodeToPtr].
	LpszClass      *uint16 // Convert to/from string with [wstr.DecodePtr] and [wstr.EncodeToPtr].
	ExStyle        co.WS_EX
}

// [CURSORINFO] struct, with C memory layout.
//
// ⚠️ You must call [CURSORINFO.SetCbSize] to initialize the struct.
//
// Example:
//
//	var ci win.CURSORINFO
//	ci.SetCbSize()
//
// [CURSORINFO]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-cursorinfo
type CURSORINFO struct {
	cbSize      uint32
	Flags       co.CURSOR
	HCursor     HCURSOR
	PtScreenPos POINT
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (ci *CURSORINFO) SetCbSize() {
	ci.cbSize = uint32(unsafe.Sizeof(*ci))
}

// [CWPRETSTRUCT] struct, with C memory layout.
//
// Passed to [SetWindowsHookEx] callback with [co.WH_CALLWNDPROCRET].
//
// [CWPRETSTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-cwpretstruct
type CWPRETSTRUCT struct {
	LResult uintptr // LRESULT
	LParam  LPARAM
	WParam  WPARAM
	Message co.WM
	HWnd    HWND
}

// [CWPSTRUCT] struct, with C memory layout.
//
// Passed to [SetWindowsHookEx] callback with [co.WH_CALLWNDPROC].
//
// [CWPSTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-cwpstruct
type CWPSTRUCT struct {
	Lparam  LPARAM
	WParam  WPARAM
	Message co.WM
	HWnd    HWND
}

// [DEBUGHOOKINFO] struct, with C memory layout.
//
// Passed to [SetWindowsHookEx] callback with [co.WH_DEBUG].
//
// [DEBUGHOOKINFO]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-debughookinfo
type DEBUGHOOKINFO struct {
	IdThread          uint32
	IdThreadInstaller uint32
	LParam            LPARAM
	WParam            WPARAM
	Code              int32
}

// [DELETEITEMSTRUCT] struct, with C memory layout.
//
// [DELETEITEMSTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-deleteitemstruct
type DELETEITEMSTRUCT struct {
	CtlType  co.ODT_C
	CtlID    uint32
	ItemID   uint32
	HwndItem HWND
	ItemData uintptr // ULONG_PTR
}

// [DISPLAY_DEVICE] struct, with C memory layout.
//
// ⚠️ You must call [DISPLAY_DEVICE.SetCb] to initialize the struct.
//
// Example:
//
//	var dd win.DISPLAY_DEVICE
//	dd.SetCb()
//
// [DISPLAY_DEVICE]: https://learn.microsoft.com/en-us/windows/win32/api/wingdi/ns-wingdi-display_devicew
type DISPLAY_DEVICE struct {
	cb           uint32
	deviceName   [32]uint16
	deviceString [128]uint16
	StateFlags   co.DISPLAY_DEVICE
	deviceID     [128]uint16
	deviceKey    [128]uint16
}

// Sets the internal cb field to the size of the struct, correctly initializing
// it.
func (dd *DISPLAY_DEVICE) SetCb() {
	dd.cb = uint32(unsafe.Sizeof(*dd))
}

func (dd *DISPLAY_DEVICE) DeviceName() string {
	return wstr.DecodeSlice(dd.deviceName[:])
}
func (dd *DISPLAY_DEVICE) SetDeviceName(val string) {
	wstr.EncodeToBuf(dd.deviceName[:], val)
}

func (dd *DISPLAY_DEVICE) DeviceString() string {
	return wstr.DecodeSlice(dd.deviceString[:])
}
func (dd *DISPLAY_DEVICE) SetDeviceString(val string) {
	wstr.EncodeToBuf(dd.deviceString[:], val)
}

func (dd *DISPLAY_DEVICE) DeviceID() string {
	return wstr.DecodeSlice(dd.deviceID[:])
}
func (dd *DISPLAY_DEVICE) SetDeviceID(val string) {
	wstr.EncodeToBuf(dd.deviceID[:], val)
}

func (dd *DISPLAY_DEVICE) DeviceKey() string {
	return wstr.DecodeSlice(dd.deviceKey[:])
}
func (dd *DISPLAY_DEVICE) SetDeviceKey(val string) {
	wstr.EncodeToBuf(dd.deviceKey[:], val)
}

// [DLGTEMPLATE] struct, with C memory layout.
//
// [DLGTEMPLATE]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-dlgtemplate
type DLGTEMPLATE struct {
	Style           co.WS
	DwExtendedStyle co.WS_EX
	Cdit            uint16
	X, Y, Cx, Cy    int16
}

// [DRAWITEMSTRUCT] struct, with C memory layout.
//
// [DRAWITEMSTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-drawitemstruct
type DRAWITEMSTRUCT struct {
	CtlType    co.ODT
	CtlID      uint32
	ItemID     uint32
	ItemAction co.ODA
	ItemState  co.ODS
	HwndItem   HWND
	Hdc        HDC
	RcItem     RECT
	ItemData   uintptr // ULONG_PTR
}

// [DRAWTEXTPARAMS] struct, with C memory layout.
//
// ⚠️ You must call [DRAWTEXTPARAMS.SetCbSize] to initialize the struct.
//
// Example:
//
//	var dtp win.DRAWTEXTPARAMS
//	dtp.SetCbSize()
//
// [DRAWTEXTPARAMS]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-drawtextparams
type DRAWTEXTPARAMS struct {
	cbSize      uint32
	TabLength   int32
	LeftMargin  int32
	RightMargin int32
	LengthDrawn uint32
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (dtp *DRAWTEXTPARAMS) SetCbSize() {
	dtp.cbSize = uint32(unsafe.Sizeof(*dtp))
}

// [FLASHWINFO] struct, with C memory layout.
//
// ⚠️ You must call [DRAWTEXTPARAMS.SetCbSize] to initialize the struct.
//
// Example:
//
//	var fwi win.FLASHWINFO
//	fwi.SetCbSize()
//
// [FLASHWINFO]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-flashwinfo
type FLASHWINFO struct {
	cbSize    uint32
	Hwnd      HWND
	DwFlags   co.FLASHW
	UCount    uint32
	DwTimeout uint32
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (fwi *FLASHWINFO) SetCbSize() {
	fwi.cbSize = uint32(unsafe.Sizeof(*fwi))
}

// [GUITHREADINFO] struct, with C memory layout.
//
// ⚠️ You must call [GUITHREADINFO.SetCbSize] to initialize the struct.
//
// Example:
//
//	var gti win.GUITHREADINFO
//	gti.SetCbSize()
//
// [GUITHREADINFO]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-guithreadinfo
type GUITHREADINFO struct {
	cbSize        uint32
	Flags         co.GUI
	HwndActive    HWND
	HwndFocus     HWND
	HwndCapture   HWND
	HwndMenuOwner HWND
	HwndMoveSize  HWND
	HwndCaret     HWND
	RcCaret       RECT
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (gti *GUITHREADINFO) SetCbSize() {
	gti.cbSize = uint32(unsafe.Sizeof(*gti))
}

// [HARDWAREINPUT] struct, with C memory layout.
//
// [HARDWAREINPUT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-hardwareinput
type HARDWAREINPUT struct {
	UMsg    uint32
	WParamL uint16
	WParamH uint16
}

// [HELPINFO] struct, with C memory layout.
//
// ⚠️ You must call [HELPINFO.SetCbSize] to initialize the struct.
//
// Example:
//
//	var hi win.HELPINFO
//	hi.SetCbSize()
//
// [HELPINFO]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-helpinfo
type HELPINFO struct {
	cbSize       uint32
	IContextType co.HELPINFO
	ICtrlId      int32
	HItemHandle  HANDLE
	DwContextId  uintptr // DWORD_PTR
	MousePos     POINT
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (hi *HELPINFO) SetCbSize() {
	hi.cbSize = uint32(unsafe.Sizeof(*hi))
}

// [ICONINFO] struct, with C memory layout.
//
// [ICONINFO]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-iconinfo
type ICONINFO struct {
	FIcon    BOOL
	XHotspot uint32
	YHotspot uint32
	HbmMask  HBITMAP
	HbmColor HBITMAP
}

// [ICONINFOEX] struct, with C memory layout.
//
// ⚠️ You must call [ICONINFOEX.SetCbSize] to initialize the struct.
//
// Example:
//
//	var iix win.ICONINFOEX
//	iix.SetCbSize()
//
// [ICONINFOEX]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-iconinfoexw
type ICONINFOEX struct {
	cbSize    uint32
	FIcon     BOOL
	XHotspot  uint32
	YHotspot  uint32
	HbmMask   HBITMAP
	HbmColor  HBITMAP
	WResID    uint16
	szModName [utl.MAX_PATH]uint16
	szResName [utl.MAX_PATH]uint16
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (iix *ICONINFOEX) SetCbSize() {
	iix.cbSize = uint32(unsafe.Sizeof(*iix))
}

func (iix *ICONINFOEX) SzModName() string {
	return wstr.DecodeSlice(iix.szModName[:])
}
func (iix *ICONINFOEX) SetSzModName(val string) {
	wstr.EncodeToBuf(iix.szModName[:], val)
}

func (iix *ICONINFOEX) SzResName() string {
	return wstr.DecodeSlice(iix.szResName[:])
}
func (iix *ICONINFOEX) SetSzResName(val string) {
	wstr.EncodeToBuf(iix.szResName[:], val)
}

// [INPUT] struct, with C memory layout.
//
// [INPUT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-input
type INPUT struct {
	Type co.INPUT
	mi   MOUSEINPUT // union with KEYBDINPUT and HARDWAREINPUT
}

func (i *INPUT) MouseInput() *MOUSEINPUT {
	return &i.mi
}
func (i *INPUT) KeybdInput() *KEYBDINPUT {
	return (*KEYBDINPUT)(unsafe.Pointer(&i.mi))
}
func (i *INPUT) HardwareInput() *HARDWAREINPUT {
	return (*HARDWAREINPUT)(unsafe.Pointer(&i.mi))
}

func (i *INPUT) SetMouseInput(mi MOUSEINPUT) {
	i.Type = co.INPUT_MOUSE
	*i.MouseInput() = mi
}
func (i *INPUT) SetKeybdInput(ki KEYBDINPUT) {
	i.Type = co.INPUT_KEYBOARD
	*i.KeybdInput() = ki
}
func (i *INPUT) SetHardwareInput(hi HARDWAREINPUT) {
	i.Type = co.INPUT_HARDWARE
	*i.HardwareInput() = hi
}

// [KBDLLHOOKSTRUCT] struct, with C memory layout.
//
// Passed to [SetWindowsHookEx] callback with [co.WH_KEYBOARD_LL].
//
// [KBDLLHOOKSTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-kbdllhookstruct
type KBDLLHOOKSTRUCT struct {
	vkCode      uint32 // should be uint16
	ScanCode    uint32
	Flags       co.LLKHF
	time        uint32
	DwExtraInfo uintptr // ULONG_PTR
}

// Returns the virtual-key code.
func (khs *KBDLLHOOKSTRUCT) VkCode() co.VK {
	return co.VK(khs.vkCode)
}

// Equivalent to [GetMessageTime].
func (khs *KBDLLHOOKSTRUCT) Time() time.Duration {
	return time.Duration(uintptr(khs.time) * uintptr(time.Millisecond))
}

// [KEYBDINPUT] struct, with C memory layout.
//
// [KEYBDINPUT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-keybdinput
type KEYBDINPUT struct {
	WVk         co.VK
	WScan       uint16
	DwFlags     co.KEYEVENTF
	Time        uint32
	DwExtraInfo uintptr
}

// [MOUSEINPUT] struct, with C memory layout.
//
// [MOUSEINPUT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-mouseinput
type MOUSEINPUT struct {
	Dx          int32
	Dy          int32
	MouseData   uint32
	DwFlags     co.MOUSEEVENTF
	Time        uint32
	DwExtraInto uintptr
}

// Second message [parameter].
//
// [parameter]: https://learn.microsoft.com/en-us/windows/win32/winprog/windows-data-types#lparam
type LPARAM uintptr

// [MAKELPARAM] macro.
//
// [MAKELPARAM]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-makelparam
func MAKELPARAM(lo, hi uint16) LPARAM {
	return LPARAM(MAKELONG(lo, hi))
}

func (lp LPARAM) LoWord() uint16 {
	return LOWORD(uint32(lp))
}
func (lp LPARAM) HiWord() uint16 {
	return HIWORD(uint32(lp))
}

func (lp LPARAM) MakePoint() POINT {
	return POINT{
		X: int32(lp.LoWord()),
		Y: int32(lp.HiWord()),
	}
}
func (lp LPARAM) MakeSize() SIZE {
	return SIZE{
		Cx: int32(lp.LoWord()),
		Cy: int32(lp.HiWord()),
	}
}

// [MDINEXTMENU] struct, with C memory layout.
//
// [MDINEXTMENU]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-mdinextmenu
type MDINEXTMENU struct {
	HmenuIn   HMENU
	HmenuNext HMENU
	HwndNext  HWND
}

// [MENUGETOBJECTINFO] struct, with C memory layout.
//
// [MENUGETOBJECTINFO]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-menugetobjectinfo
type MENUGETOBJECTINFO struct {
	DwFlags co.MNGOF
	UPos    uint32
	Hmenu   HMENU
	Riid    uintptr // PVOID
	PvObj   uintptr // PVOID
}

// [MENUINFO] struct, with C memory layout.
//
// ⚠️ You must call [MENUINFO.SetCbSize] to initialize the struct.
//
// Example:
//
//	var mi win.MENUINFO
//	mi.SetCbSize()
//
// [MENUINFO]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-menuinfo
type MENUINFO struct {
	cbSize          uint32
	FMask           co.MIM
	DwStyle         co.MNS
	CyMax           uint32
	HbrBack         HBRUSH
	DwContextHelpID uint32
	DwMenuData      uintptr // ULONG_PTR
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (mi *MENUINFO) SetCbSize() {
	mi.cbSize = uint32(unsafe.Sizeof(*mi))
}

// [MENUITEMINFO] struct, with C memory layout.
//
// ⚠️ You must call [MENUITEMINFO.SetCbSize] to initialize the struct.
//
// Example:
//
//	var mii win.MENUITEMINFO
//	mii.SetCbSize()
//
// [MENUITEMINFO]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-menuiteminfow
type MENUITEMINFO struct {
	cbSize        uint32
	FMask         co.MIIM
	FType         co.MFT
	FState        co.MFS
	WId           uint32
	HSubMenu      HMENU
	HBmpChecked   HBITMAP
	HBmpUnchecked HBITMAP
	DwItemData    uintptr // ULONG_PTR
	DwTypeData    *uint16 // Content changes according to fType.
	Cch           uint32
	HBmpItem      HBITMAP
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (mii *MENUITEMINFO) SetCbSize() {
	mii.cbSize = uint32(unsafe.Sizeof(*mii))
}

// [MINMAXINFO] struct, with C memory layout.
//
// [MINMAXINFO]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-minmaxinfo
type MINMAXINFO struct {
	ptReserved     POINT
	PtMaxSize      POINT
	PtMaxPosition  POINT
	PtMinTrackSize POINT
	PtMaxTrackSize POINT
}

// [MONITORINFOEX] struct, with C memory layout.
//
// ⚠️ You must call [MONITORINFOEX.SetCbSize] to initialize the struct.
//
// Example:
//
//	var mix win.MONITORINFOEX
//	mix.SetCbSize()
//
// [MONITORINFOEX]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-monitorinfoexw
type MONITORINFOEX struct {
	cbSize    uint32
	RcMonitor RECT
	RcWork    RECT
	DwFlags   co.MONITORINFOF
	szDevice  [utl.CCHDEVICENAME]uint16
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (mix *MONITORINFOEX) SetCbSize() {
	mix.cbSize = uint32(unsafe.Sizeof(*mix))
}

func (mix *MONITORINFOEX) SzDevice() string {
	return wstr.DecodeSlice(mix.szDevice[:])
}
func (mix *MONITORINFOEX) SetSzDevice(val string) {
	wstr.EncodeToBuf(mix.szDevice[:], val)
}

// [MSG] struct, with C memory layout.
//
// [MSG]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-msg
type MSG struct {
	HWnd   HWND
	Msg    co.WM
	WParam WPARAM
	LParam LPARAM
	Time   uint32
	Pt     POINT
}

// [MSLLHOOKSTRUCT] struct, with C memory layout.
//
// Passed to [SetWindowsHookEx] callback with [co.WH_MOUSE_LL].
//
// [MSLLHOOKSTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-msllhookstruct
type MSLLHOOKSTRUCT struct {
	Pt          POINT
	MouseData   uint32
	Flags       co.LLMHF
	time        uint32
	DwExtraInfo uintptr // ULONG_PTR
}

// Equivalent to [GetMessageTime].
func (mhs *MSLLHOOKSTRUCT) Time() time.Duration {
	return time.Duration(uintptr(mhs.time) * uintptr(time.Millisecond))
}

// [NCCALCSIZE_PARAMS] struct, with C memory layout.
//
// [NCCALCSIZE_PARAMS]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-nccalcsize_params
type NCCALCSIZE_PARAMS struct {
	Rgrc  [3]RECT
	Lppos *WINDOWPOS
}

// [NONCLIENTMETRICS] struct, with C memory layout.
//
// ⚠️ You must call [NONCLIENTMETRICS.SetCbSize] to initialize the struct.
//
// Example:
//
//	var ncm win.NONCLIENTMETRICS
//	ncm.SetCbSize()
//
// [NONCLIENTMETRICS]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-nonclientmetricsw
type NONCLIENTMETRICS struct {
	cbSize             uint32
	IBorderWidth       int32
	IScrollWidth       int32
	IScrollHeight      int32
	ICaptionWidth      int32
	ICaptionHeight     int32
	LfCaptionFont      LOGFONT
	ISmCaptionWidth    int32
	ISmCaptionHeight   int32
	LfSmCaptionFont    LOGFONT
	IMenuWidth         int32
	IMenuHeight        int32
	LfMenuFont         LOGFONT
	LfStatusFont       LOGFONT
	LfMessageFont      LOGFONT
	IPaddedBorderWidth int32
}

func (ncm *NONCLIENTMETRICS) CbSize() uint32 {
	return ncm.cbSize
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (ncm *NONCLIENTMETRICS) SetCbSize() {
	ncm.cbSize = uint32(unsafe.Sizeof(*ncm))
	if !IsWindowsVistaOrGreater() {
		ncm.cbSize -= uint32(unsafe.Sizeof(ncm.IBorderWidth))
	}
}

// [PAINTSTRUCT] struct, with C memory layout.
//
// [PAINTSTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-paintstruct
type PAINTSTRUCT struct {
	Hdc         HDC
	FErase      BOOL
	RcPaint     RECT
	fRestore    BOOL
	fIncUpdate  BOOL
	rgbReserved [32]byte
}

// [POINT] struct, with C memory layout.
//
// Basic point structure, with x and y coordinates.
//
// [POINT]: https://learn.microsoft.com/en-us/windows/win32/api/windef/ns-windef-point
type POINT struct {
	X, Y int32
}

// Serializes the POINT into uint64, then casts to uintptr.
func (p *POINT) serializeUint64() uintptr {
	return uintptr(utl.Make64(uint32(p.X), uint32(p.Y)))
}

// [POWERBROADCAST_SETTING] struct, with C memory layout.
//
// [POWERBROADCAST_SETTING]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-powerbroadcast_setting
type POWERBROADCAST_SETTING struct {
	PowerSetting co.POWER_GUID
	DataLength   uint32
	data         [1]uint8
}

func (pbs *POWERBROADCAST_SETTING) Data(i int) unsafe.Pointer {
	return unsafe.Pointer(&pbs.data[i])
}

// [RECT] struct, with C memory layout.
//
// Basic rectangle structure, with left, top, right and bottom values.
//
// [RECT]: https://learn.microsoft.com/en-us/windows/win32/api/windef/ns-windef-rect
type RECT struct {
	Left, Top, Right, Bottom int32
}

// [SCROLLINFO] struct, with C memory layout.
//
// ⚠️ You must call [SCROLLINFO.SetCbSize] to initialize the struct.
//
// Example:
//
//	var si win.SCROLLINFO
//	si.SetCbSize()
//
// [SCROLLINFO]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-scrollinfo
type SCROLLINFO struct {
	cbSize   uint32
	Mask     co.SIF
	Min      int32
	Max      int32
	Page     uint32
	Pos      int32
	TrackPos int32
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (si *SCROLLINFO) SetCbSize() {
	si.cbSize = uint32(unsafe.Sizeof(*si))
}

// [SIZE] struct, with C memory layout.
//
// Basic area size structure, with cx and cy values.
//
// [SIZE]: https://learn.microsoft.com/en-us/windows/win32/api/windef/ns-windef-size
type SIZE struct {
	Cx, Cy int32
}

// [STYLESTRUCT] for WS styles, with C memory layout.
//
// [STYLESTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-stylestruct
type STYLESTRUCT_WS struct {
	StyleOld co.WS
	StyleNew co.WS
}

// [STYLESTRUCT] for WS_EX styles, with C memory layout.
//
// [STYLESTRUCT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-stylestruct
type STYLESTRUCT_WSEX struct {
	StyleOld co.WS_EX
	StyleNew co.WS_EX
}

// [TITLEBARINFO] struct, with C memory layout.
//
// ⚠️ You must call [TITLEBARINFO.SetCbSize] to initialize the struct.
//
// Example:
//
//	var ti win.TITLEBARINFO
//	ti.SetCbSize()
//
// [TITLEBARINFO]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-titlebarinfo
type TITLEBARINFO struct {
	cbSize     uint32
	RcTitleBar RECT
	Rgstate    [utl.CCHILDREN_TITLEBAR + 1]uint32
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (ti *TITLEBARINFO) SetCbSize() {
	ti.cbSize = uint32(unsafe.Sizeof(*ti))
}

// [TITLEBARINFOEX] struct, with C memory layout.
//
// ⚠️ You must call [TITLEBARINFOEX.SetCbSize] to initialize the struct.
//
// Example:
//
//	var tix win.TITLEBARINFOEX
//	tix.SetCbSize()
//
// [TITLEBARINFOEX]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-titlebarinfoex
type TITLEBARINFOEX struct {
	cbSize     uint32
	RcTitleBar RECT
	Rgstate    [utl.CCHILDREN_TITLEBAR + 1]uint32
	Rgrect     [utl.CCHILDREN_TITLEBAR + 1]RECT
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (tme *TITLEBARINFOEX) SetCbSize() {
	tme.cbSize = uint32(unsafe.Sizeof(*tme))
}

// [TRACKMOUSEEVENT] struct, with C memory layout.
//
// ⚠️ You must call [TRACKMOUSEEVENT.SetCbSize] to initialize the struct.
//
// Example:
//
//	var tme win.TRACKMOUSEEVENT
//	tme.SetCbSize()
//
// [TRACKMOUSEEVENT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-trackmouseevent
type TRACKMOUSEEVENT struct {
	cbSize      uint32
	DwFlags     co.TME
	HwndTrack   HWND
	DwHoverTime uint32
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (tme *TRACKMOUSEEVENT) SetCbSize() {
	tme.cbSize = uint32(unsafe.Sizeof(*tme))
}

// [VIDEOPARAMETERS] struct.
//
// ⚠️ You must call [VIDEOPARAMETERS.SetGuid] to initialize the struct.
//
// Example:
//
//	var vp win.VIDEOPARAMETERS
//	vp.SetGuid()
//
// [VIDEOPARAMETERS]: https://learn.microsoft.com/en-us/previous-versions/dd145196(v=vs.85)
type VIDEOPARAMETERS struct {
	guid                  co.GUID
	dwOffset              uint32
	DwCommand             co.VP_COMMAND
	DwFlags               co.VP_FLAGS
	DwMode                co.VP_MODE
	DwTVStandard          co.VP_TV
	DwAvailableModes      co.VP_MODE
	DwAvailableTVStandard co.VP_TV
	DwFlickerFilter       uint32
	DwOverScanX           uint32
	DwOverScanY           uint32
	DwMaxUnscaledX        uint32
	DwMaxUnscaledY        uint32
	DwPositionX           uint32
	DwPositionY           uint32
	DwBrightness          uint32
	DwContrast            uint32
	DwCPType              co.VP_CP_TYPE
	DwCPCommand           co.VP_CP_CMD
	DwCPStandard          uint32
	DwCPKey               uint32
	BCP_APSTriggerBits    uint32
	BOEMCopyProtection    [256]uint8
}

// Sets the internal guid field of the struct, correctly initializing it.
func (vp *VIDEOPARAMETERS) SetGuid() {
	vp.guid = co.GUID{0x02c62061, 0x1097, 0x11d1, [8]byte{0x92, 0x0f, 0x00, 0xa0, 0x24, 0xdf, 0x15, 0x6e}}
}

// [WINDOWPLACEMENT] struct, with C memory layout.
//
// ⚠️ You must call [WINDOWPLACEMENT.SetLength] to initialize the struct.
//
// Example:
//
//	var wp win.WINDOWPLACEMENT
//	wp.SetLength()
//
// [WINDOWPLACEMENT]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-windowplacement
type WINDOWPLACEMENT struct {
	length           uint32
	Flags            co.WPF
	ShowCmd          co.SW
	PtMinPosition    POINT
	PtMaxPosition    POINT
	RcNormalPosition RECT
}

// Sets the internal length field to the size of the struct, correctly
// initializing it.
func (wp *WINDOWPLACEMENT) SetLength() {
	wp.length = uint32(unsafe.Sizeof(*wp))
}

// [WINDOWPOS] struct, with C memory layout.
//
// [WINDOWPOS]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-windowpos
type WINDOWPOS struct {
	HwndInsertAfter HWND
	Hwnd            HWND
	X, Y, Cx, Cy    int32
	Flags           co.SWP
}

// [WNDCLASSEX] struct, with C memory layout.
//
// ⚠️ You must call [WNDCLASSEX.SetCbSize] to initialize the struct.
//
// Example:
//
//	var wcx win.WNDCLASSEX
//	wcx.SetCbSize()
//
// [WNDCLASSEX]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-wndclassexw
type WNDCLASSEX struct {
	cbSize        uint32
	Style         co.CS
	LpfnWndProc   uintptr // WNDPROC
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     HINSTANCE
	HIcon         HICON
	HCursor       HCURSOR
	HbrBackground HBRUSH
	LpszMenuName  uintptr
	LpszClassName *uint16 // Convert to/from string with [wstr.DecodePtr] and [wstr.EncodeToPtr].
	HIconSm       HICON
}

// Sets the internal cbSize field to the size of the struct, correctly
// initializing it.
func (wcx *WNDCLASSEX) SetCbSize() {
	wcx.cbSize = uint32(unsafe.Sizeof(*wcx))
}

// First message [parameter].
//
// [parameter]: https://learn.microsoft.com/en-us/windows/win32/winprog/windows-data-types#wparam
type WPARAM uintptr

// [MAKEWPARAM] macro.
//
// [MAKEWPARAM]: https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-makewparam
func MAKEWPARAM(lo, hi uint16) WPARAM {
	return WPARAM(MAKELONG(lo, hi))
}

func (wp WPARAM) LoWord() uint16 {
	return LOWORD(uint32(wp))
}
func (wp WPARAM) HiWord() uint16 {
	return HIWORD(uint32(wp))
}

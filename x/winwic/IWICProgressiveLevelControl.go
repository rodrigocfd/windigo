//go:build windows

package winwic

import (
	"syscall"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/internal/utl"
	"github.com/rodrigocfd/windigo/win"
	"github.com/rodrigocfd/windigo/x/cowic"
)

// [IWICProgressiveLevelControl] COM interface.
//
// [IWICProgressiveLevelControl]: https://learn.microsoft.com/en-us/windows/win32/api/wincodec/nn-wincodec-iwicprogressivelevelcontrol
type IWICProgressiveLevelControl struct{ win.IUnknown }

type _IWICProgressiveLevelControlVt struct {
	utl.IUnknownVt
	GetLevelCount   uintptr
	GetCurrentLevel uintptr
	SetCurrentLevel uintptr
}

// Returns the unique COM [interface ID].
//
// [interface ID]: https://learn.microsoft.com/en-us/office/client-developer/outlook/mapi/iid
func (*IWICProgressiveLevelControl) IID() *co.IID {
	return &cowic.IID_IWICProgressiveLevelControl
}

// [AddRef] method.
//
// [AddRef]: https://learn.microsoft.com/en-us/windows/win32/api/unknwn/nf-unknwn-iunknown-addref
func (me *IWICProgressiveLevelControl) AddRef(releaser *win.OleReleaser) *IWICProgressiveLevelControl {
	return utl.OleNewFromAddRef[*IWICProgressiveLevelControl](me, releaser)
}

// [GetCurrentLevel] method.
//
// [GetCurrentLevel]: https://learn.microsoft.com/en-us/windows/win32/api/wincodec/nf-wincodec-iwicprogressivelevelcontrol-getcurrentlevel
func (me *IWICProgressiveLevelControl) GetCurrentLevel() (int, error) {
	var level uint32
	ret, _, _ := syscall.SyscallN(
		utl.Vt[_IWICProgressiveLevelControlVt](me.Ppvt()).GetCurrentLevel,
		me.Ppvt(),
		uintptr(unsafe.Pointer(&level)))
	if hr := co.HRESULT(ret); hr != co.HRESULT_S_OK {
		return 0, hr
	}
	return int(level), nil
}

// [GetLevelCount] method.
//
// [GetLevelCount]: https://learn.microsoft.com/en-us/windows/win32/api/wincodec/nf-wincodec-iwicprogressivelevelcontrol-getlevelcount
func (me *IWICProgressiveLevelControl) GetLevelCount() (int, error) {
	var level uint32
	ret, _, _ := syscall.SyscallN(
		utl.Vt[_IWICProgressiveLevelControlVt](me.Ppvt()).GetLevelCount,
		me.Ppvt(),
		uintptr(unsafe.Pointer(&level)))
	if hr := co.HRESULT(ret); hr != co.HRESULT_S_OK {
		return 0, hr
	}
	return int(level), nil
}

// [SetCurrentLevel] method.
//
// [SetCurrentLevel]: https://learn.microsoft.com/en-us/windows/win32/api/wincodec/nf-wincodec-iwicprogressivelevelcontrol-setcurrentlevel
func (me *IWICProgressiveLevelControl) SetCurrentLevel(level int) error {
	ret, _, _ := syscall.SyscallN(
		utl.Vt[_IWICProgressiveLevelControlVt](me.Ppvt()).SetCurrentLevel,
		me.Ppvt(),
		uintptr(uint32(level)))
	return utl.HresultToError(ret)
}

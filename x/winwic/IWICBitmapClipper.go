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

// [IWICBitmapClipper] COM interface.
//
// [IWICBitmapClipper]: https://learn.microsoft.com/en-us/windows/win32/api/wincodec/nn-wincodec-iwicbitmapclipper
type IWICBitmapClipper struct{ IWICBitmapSource }

type _IWICBitmapClipperVt struct {
	_IWICBitmapSourceVt
	Initialize uintptr
}

// Returns the unique COM [interface ID].
//
// [interface ID]: https://learn.microsoft.com/en-us/office/client-developer/outlook/mapi/iid
func (*IWICBitmapClipper) IID() *co.IID {
	return &cowic.IID_IWICBitmapClipper
}

// [AddRef] method.
//
// [AddRef]: https://learn.microsoft.com/en-us/windows/win32/api/unknwn/nf-unknwn-iunknown-addref
func (me *IWICBitmapClipper) AddRef(releaser *win.OleReleaser) *IWICBitmapClipper {
	return utl.OleNewFromAddRef[*IWICBitmapClipper](me, releaser)
}

// [Initialize] method.
//
// [Initialize]: https://learn.microsoft.com/en-us/windows/win32/api/wincodec/nf-wincodec-iwicbitmapclipper-initialize
func (me *IWICBitmapClipper) Initialize(source *IWICBitmapSource, rcSource WICRect) error {
	ret, _, _ := syscall.SyscallN(
		utl.Vt[_IWICBitmapClipperVt](me.Ppvt()).Initialize,
		me.Ppvt(),
		source.Ppvt(),
		uintptr(unsafe.Pointer(&rcSource)))
	return utl.HresultToError(ret)
}

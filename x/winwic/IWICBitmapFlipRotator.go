//go:build windows

package winwic

import (
	"syscall"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/internal/utl"
	"github.com/rodrigocfd/windigo/win"
	"github.com/rodrigocfd/windigo/x/cowic"
)

// [IWICBitmapFlipRotator] COM interface.
//
// [IWICBitmapFlipRotator]: https://learn.microsoft.com/en-us/windows/win32/api/wincodec/nn-wincodec-iwicbitmapfliprotator
type IWICBitmapFlipRotator struct{ IWICBitmapSource }

type _IWICBitmapFlipRotatorVt struct {
	_IWICBitmapSourceVt
	Initialize uintptr
}

// Returns the unique COM [interface ID].
//
// [interface ID]: https://learn.microsoft.com/en-us/office/client-developer/outlook/mapi/iid
func (*IWICBitmapFlipRotator) IID() *co.IID {
	return &cowic.IID_IWICBitmapFlipRotator
}

// [AddRef] method.
//
// [AddRef]: https://learn.microsoft.com/en-us/windows/win32/api/unknwn/nf-unknwn-iunknown-addref
func (me *IWICBitmapFlipRotator) AddRef(releaser *win.OleReleaser) *IWICBitmapFlipRotator {
	return utl.OleNewFromAddRef[*IWICBitmapFlipRotator](me, releaser)
}

// [Initialize] method.
//
// [Initialize]: https://learn.microsoft.com/en-us/windows/win32/api/wincodec/nf-wincodec-iwicbitmapfliprotator-initialize
func (me *IWICBitmapFlipRotator) Initialize(source *IWICBitmapSource, opts cowic.WICBMP_TRANS) error {
	ret, _, _ := syscall.SyscallN(
		utl.Vt[_IWICBitmapFlipRotatorVt](me.Ppvt()).Initialize,
		me.Ppvt(),
		source.Ppvt(),
		uintptr(opts))
	return utl.HresultToError(ret)
}

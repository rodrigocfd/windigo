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

// [IWICBitmapFrameChainReader] COM interface.
//
// [IWICBitmapFrameChainReader]: https://learn.microsoft.com/en-us/windows/win32/api/wincodec/nf-wincodec-iwicbitmapframechainreader-getchainedframe
type IWICBitmapFrameChainReader struct{ win.IUnknown }

type _IWICBitmapFrameChainReaderVt struct {
	utl.IUnknownVt
	GetChainedFrameCount uintptr
	GetChainedFrame      uintptr
}

// Returns the unique COM [interface ID].
//
// [interface ID]: https://learn.microsoft.com/en-us/office/client-developer/outlook/mapi/iid
func (*IWICBitmapFrameChainReader) IID() *co.IID {
	return &cowic.IID_IWICBitmapFrameChainReader
}

// [AddRef] method.
//
// [AddRef]: https://learn.microsoft.com/en-us/windows/win32/api/unknwn/nf-unknwn-iunknown-addref
func (me *IWICBitmapFrameChainReader) AddRef(releaser *win.OleReleaser) *IWICBitmapFrameChainReader {
	return utl.OleNewFromAddRef[*IWICBitmapFrameChainReader](me, releaser)
}

// [GetChainedFrame] method.
//
// [GetChainedFrame]: https://learn.microsoft.com/en-us/windows/win32/api/wincodec/nf-wincodec-iwicbitmapframechainreader-getchainedframe
func (me *IWICBitmapFrameChainReader) GetChainedFrame(
	releaser *win.OleReleaser,
	chainType cowic.WICBMP_CHAIN,
	index int,
) (*IWICBitmapFrameDecode, error) {
	var ppvtQueried uintptr
	ret, _, _ := syscall.SyscallN(
		utl.Vt[_IWICBitmapFrameChainReaderVt](me.Ppvt()).GetChainedFrame,
		me.Ppvt(),
		uintptr(chainType),
		uintptr(uint32(index)),
		uintptr(unsafe.Pointer(&ppvtQueried)))
	return utl.OleNewIfOk[*IWICBitmapFrameDecode](ret, ppvtQueried, releaser)
}

// [GetChainedFrameCount] method.
//
// [GetChainedFrameCount]: https://learn.microsoft.com/en-us/windows/win32/api/wincodec/nf-wincodec-iwicbitmapframechainreader-getchainedframecount
func (me *IWICBitmapFrameChainReader) GetChainedFrameCount(chainType cowic.WICBMP_CHAIN) (int, error) {
	var count uint32
	ret, _, _ := syscall.SyscallN(
		utl.Vt[_IWICBitmapFrameChainReaderVt](me.Ppvt()).GetChainedFrameCount,
		me.Ppvt(),
		uintptr(chainType),
		uintptr(unsafe.Pointer(&count)))
	if hr := co.HRESULT(ret); hr != co.HRESULT_S_OK {
		return 0, hr
	}
	return int(count), nil
}

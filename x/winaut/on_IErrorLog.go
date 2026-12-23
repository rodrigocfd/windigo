//go:build windows

package winaut

import (
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/internal/utl"
	"github.com/rodrigocfd/windigo/win"
	"github.com/rodrigocfd/windigo/wstr"
	"github.com/rodrigocfd/windigo/x/coaut"
)

// [IErrorLog] COM interface.
//
// Example:
//
//	rel := win.NewOleReleaser()
//	defer rel.Release()
//
//	errLog := winsh.NewIErrorLogImpl(rel)
//	errLog.AddError(func(propName string, pExcept *EXCEPINFO) co.HRESULT {
//		println(propName, pExcept.Description)
//		return co.HRESULT_S_OK
//	})
//
// [IErrorLog]: https://learn.microsoft.com/en-us/windows/win32/api/oaidl/nn-oaidl-ierrorlog
type IErrorLog struct{ win.IUnknown }

// Returns the unique [COM] [interface ID].
//
// [COM]: https://learn.microsoft.com/en-us/windows/win32/com/component-object-model--com--portal
// [interface ID]: https://learn.microsoft.com/en-us/office/client-developer/outlook/mapi/iid
func (*IErrorLog) IID() *co.IID {
	return &coaut.IID_IErrorLog
}

// [AddRef] method.
//
// [AddRef]: https://learn.microsoft.com/en-us/windows/win32/api/unknwn/nf-unknwn-iunknown-addref
func (me *IErrorLog) AddRef(releaser *win.OleReleaser) *IErrorLog {
	return utl.OleNewFromAddRef[*IErrorLog](me, releaser)
}

type _IErrorLogImpl struct {
	vt       _IErrorLogVt
	counter  uint32
	addError func(propName string, pExcep *EXCEPINFO) co.HRESULT
}

// Implements [IErrorlog].
//
// [IErrorLog]: https://learn.microsoft.com/en-us/windows/win32/api/oaidl/nn-oaidl-ierrorlog
func NewIErrorLogImpl(releaser *win.OleReleaser) *IErrorLog {
	native_IErrorLogVt.init()
	pImpl := &_IErrorLogImpl{ // has Go function pointers, so cannot be allocated on the OS heap
		vt:      native_IErrorLogVt, // simply copy the syscall callback pointers
		counter: 1,
	}
	utl.PtrCache.Add(unsafe.Pointer(pImpl)) // keep ptr
	ppImpl := &pImpl
	utl.PtrCache.Add(unsafe.Pointer(ppImpl)) // also keep ptr ptr
	return utl.OleNew[*IErrorLog](uintptr(unsafe.Pointer(ppImpl)), releaser)
}

// Defines [AddError] method.
//
// [AddError]: https://learn.microsoft.com/en-us/windows/win32/api/oaidl/nf-oaidl-ierrorlog-adderror
func (me *IErrorLog) AddError(
	fun func(propName string, pExcept *EXCEPINFO) co.HRESULT,
) {
	utl.Vt[_IErrorLogImpl](me.Ppvt()).addError = fun
}

type _IErrorLogVt struct {
	utl.IUnknownVt
	AddError uintptr
}

var native_IErrorLogVt _IErrorLogVt // Global to keep the syscall callback pointers.

func (me *_IErrorLogVt) init() {
	if me.QueryInterface != 0 {
		return
	}

	*me = _IErrorLogVt{
		IUnknownVt: utl.IUnknownVt{
			QueryInterface: utl.OleQueryInterfaceImpl(),
			AddRef: syscall.NewCallback(
				func(ppImpl **_IErrorLogImpl) uintptr {
					newCount := atomic.AddUint32(&(**ppImpl).counter, 1)
					return uintptr(newCount)
				},
			),
			Release: syscall.NewCallback(
				func(ppImpl **_IErrorLogImpl) uintptr {
					newCount := atomic.AddUint32(&(**ppImpl).counter, ^uint32(0)) // decrement 1
					if newCount == 0 {
						utl.PtrCache.Delete(unsafe.Pointer(*ppImpl)) // now GC can collect them
						utl.PtrCache.Delete(unsafe.Pointer(ppImpl))
					}
					return uintptr(newCount)
				},
			),
		},
		AddError: syscall.NewCallback(
			func(ppImpl **_IErrorLogImpl, pszPropName *uint16, pExcepInfo *_EXCEPINFO) uintptr {
				if fun := (**ppImpl).addError; fun == nil { // user didn't define a callback
					return uintptr(co.HRESULT_S_OK)
				} else {
					return uintptr(fun(
						wstr.DecodePtr(pszPropName),
						pExcepInfo.Serialize(),
					))
				}
			},
		),
	}
}

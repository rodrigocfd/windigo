//go:build windows

package winaut

import (
	"syscall"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/internal/utl"
	"github.com/rodrigocfd/windigo/win"
	"github.com/rodrigocfd/windigo/x/coaut"
)

// [IPropertyBag] COM interface.
//
// [IPropertyBag]: https://learn.microsoft.com/en-us/windows/win32/api/oaidl/nn-oaidl-ipropertybag
type IPropertyBag struct{ win.IUnknown }

type _IPropertyBagVt struct {
	utl.IUnknownVt
	Read  uintptr
	Write uintptr
}

// Returns the unique COM [interface ID].
//
// [interface ID]: https://learn.microsoft.com/en-us/office/client-developer/outlook/mapi/iid
func (*IPropertyBag) IID() *co.IID {
	return &coaut.IID_IPropertyBag
}

// [AddRef] method.
//
// [AddRef]: https://learn.microsoft.com/en-us/windows/win32/api/unknwn/nf-unknwn-iunknown-addref
func (me *IPropertyBag) AddRef(releaser *win.OleReleaser) *IPropertyBag {
	return utl.OleNewFromAddRef[*IPropertyBag](me, releaser)
}

// [Read] method.
//
// [Read]: https://learn.microsoft.com/en-us/windows/win32/api/oaidl/nf-oaidl-ipropertybag-read
func (me *IPropertyBag) Read(
	releaser *win.OleReleaser,
	propName string,
	errorLog *IErrorLog,
) (*VARIANT, error) {
	bstrPropName, err := SysAllocString(propName)
	if err != nil {
		return nil, err
	}
	defer bstrPropName.SysFreeString()

	result := NewVariant(releaser, nil)

	ret, _, _ := syscall.SyscallN(
		utl.Vt[_IPropertyBagVt](me.Ppvt()).Read,
		me.Ppvt(),
		uintptr(bstrPropName),
		uintptr(unsafe.Pointer(result)),
		utl.OlePpvtOrNil(errorLog))
	if hr := co.HRESULT(ret); hr == co.HRESULT_S_OK {
		return result, nil
	} else {
		return nil, hr
	}
}

// [Write] method.
//
// [Write]: https://learn.microsoft.com/en-us/windows/win32/api/oaidl/nf-oaidl-ipropertybag-write
func (me *IPropertyBag) Write(propName string, value *VARIANT) error {
	bstrPropName, err := SysAllocString(propName)
	if err != nil {
		return err
	}
	defer bstrPropName.SysFreeString()

	ret, _, _ := syscall.SyscallN(
		utl.Vt[_IPropertyBagVt](me.Ppvt()).Write,
		me.Ppvt(),
		uintptr(bstrPropName),
		uintptr(unsafe.Pointer(value)))
	return utl.HresultToError(ret)
}

//go:build windows

package coaut

import (
	"github.com/rodrigocfd/windigo/co"
)

// [FUNCDESC] callconv.
//
// [FUNCDESC]: https://learn.microsoft.com/en-us/windows/win32/api/oaidl/ns-oaidl-funcdesc
type CALLCONV uint32

const (
	CALLCONV_FASTCALL CALLCONV = iota
	CALLCONV_CDECL
	CALLCONV_MSCPASCAL
	CALLCONV_PASCAL
	CALLCONV_MACPASCAL
	CALLCONV_STDCALL
	CALLCONV_FPFASTCALL
	CALLCONV_SYSCALL
	CALLCONV_MPWCDECL
	CALLCONV_MPWPASCAL
	CALLCONV_MAX
)

// [IDispatch.Invoke] flags.
//
// [IDispatch.Invoke]: https://learn.microsoft.com/en-us/windows/win32/api/oaidl/nf-oaidl-idispatch-invoke
type DISPATCH uint16

const (
	DISPATCH_METHOD         DISPATCH = 0x1
	DISPATCH_PROPERTYGET    DISPATCH = 0x2
	DISPATCH_PROPERTYPUT    DISPATCH = 0x4
	DISPATCH_PROPERTYPUTREF DISPATCH = 0x8
)

// [DISPPARAMS] named args.
//
// [DISPPARAMS]: https://learn.microsoft.com/en-us/previous-versions/windows/desktop/automat/dispid-constants
type DISPID int32

const (
	DISPID_UNKNOWN     DISPID = -1
	DISPID_VALUE       DISPID = 0
	DISPID_PROPERTYPUT DISPID = -3
	DISPID_NEWENUM     DISPID = -4
	DISPID_EVALUATE    DISPID = -5
	DISPID_CONSTRUCTOR DISPID = -5
	DISPID_DESTRUCTOR  DISPID = -7
	DISPID_COLLECT     DISPID = -8
)

// [FUNCDESC] wFuncFlags.
//
// [FUNCDESC]: https://learn.microsoft.com/en-us/windows/win32/api/oaidl/ns-oaidl-funcdesc
type FUNCFLAG uint16

const (
	FUNCFLAG_FRESTRICTED       FUNCFLAG = 0x1
	FUNCFLAG_FSOURCE           FUNCFLAG = 0x2
	FUNCFLAG_FBINDABLE         FUNCFLAG = 0x4
	FUNCFLAG_FREQUESTEDIT      FUNCFLAG = 0x8
	FUNCFLAG_FDISPLAYBIND      FUNCFLAG = 0x10
	FUNCFLAG_FDEFAULTBIND      FUNCFLAG = 0x20
	FUNCFLAG_FHIDDEN           FUNCFLAG = 0x40
	FUNCFLAG_FUSESGETLASTERROR FUNCFLAG = 0x80
	FUNCFLAG_FDEFAULTCOLLELEM  FUNCFLAG = 0x100
	FUNCFLAG_FUIDEFAULT        FUNCFLAG = 0x200
	FUNCFLAG_FNONBROWSABLE     FUNCFLAG = 0x400
	FUNCFLAG_FREPLACEABLE      FUNCFLAG = 0x800
	FUNCFLAG_FIMMEDIATEBIND    FUNCFLAG = 0x1000
)

// [FUNCDESC] funckind.
//
// [FUNCDESC]: https://learn.microsoft.com/en-us/windows/win32/api/oaidl/ns-oaidl-funcdesc
type FUNCKIND uint32

const (
	FUNCKIND_VIRTUAL FUNCKIND = iota
	FUNCKIND_PUREVIRTUAL
	FUNCKIND_NONVIRTUAL
	FUNCKIND_STATIC
	FUNCKIND_DISPATCH
)

// [IDLDESC] wIDLFlags.
//
// [IDLDESC]: https://learn.microsoft.com/en-us/previous-versions/windows/embedded/aa515591(v=msdn.10)
type IDLFLAG uint16

const (
	IDLFLAG_NONE    IDLFLAG = 0
	IDLFLAG_FIN     IDLFLAG = 0x01
	IDLFLAG_FOUT    IDLFLAG = 0x02
	IDLFLAG_FLCID   IDLFLAG = 0x04
	IDLFLAG_FRETVAL IDLFLAG = 0x08
)

// Oleaut IID identifier.
var (
	IID_IDispatch    = co.IID(co.GUID{0x00020400, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}})
	IID_IErrorLog    = co.IID(co.GUID{0x3127ca40, 0x446e, 0x11ce, [8]byte{0x81, 0x35, 0x00, 0xaa, 0x00, 0x4b, 0xb8, 0x51}})
	IID_IPicture     = co.IID(co.GUID{0x7bf80980, 0xbf32, 0x101a, [8]byte{0x8b, 0xbb, 0x00, 0xaa, 0x00, 0x30, 0x0c, 0xab}})
	IID_IPropertyBag = co.IID(co.GUID{0x55272a00, 0x42cb, 0x11ce, [8]byte{0x81, 0x35, 0x00, 0xaa, 0x00, 0x4b, 0xb8, 0x51}})
	IID_ITypeInfo    = co.IID(co.GUID{0x00020401, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}})
	IID_ITypeLib     = co.IID(co.GUID{0x00020402, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}})
)

// [IMPLTYPEFLAG] constants.
//
// [IMPLTYPEFLAG]: https://learn.microsoft.com/en-us/previous-versions/windows/desktop/automat/impltypeflags
type IMPLTYPEFLAG int32

const (
	IMPLTYPEFLAG_FDEFAULT       IMPLTYPEFLAG = 0x1
	IMPLTYPEFLAG_FSOURCE        IMPLTYPEFLAG = 0x2
	IMPLTYPEFLAG_FRESTRICTED    IMPLTYPEFLAG = 0x4
	IMPLTYPEFLAG_FDEFAULTVTABLE IMPLTYPEFLAG = 0x8
)

// [FUNCDESC] invkind.
//
// [FUNCDESC]: https://learn.microsoft.com/en-us/windows/win32/api/oaidl/ns-oaidl-funcdesc
type INVOKEKIND uint32

const (
	INVOKEKIND_FUNC           INVOKEKIND = 1
	INVOKEKIND_PROPERTYGET    INVOKEKIND = 2
	INVOKEKIND_PROPERTYPUT    INVOKEKIND = 4
	INVOKEKIND_PROPERTYPUTREF INVOKEKIND = 8
)

// [PARAMFLAG] constants.
//
// [PARAMFLAG]: https://learn.microsoft.com/en-us/previous-versions/windows/desktop/automat/paramflags
type PARAMFLAG uint16

const (
	PARAMFLAG_NONE         PARAMFLAG = 0
	PARAMFLAG_FIN          PARAMFLAG = 0x1
	PARAMFLAG_FOUT         PARAMFLAG = 0x2
	PARAMFLAG_FLCID        PARAMFLAG = 0x4
	PARAMFLAG_FRETVAL      PARAMFLAG = 0x8
	PARAMFLAG_FOPT         PARAMFLAG = 0x10
	PARAMFLAG_FHASDEFAULT  PARAMFLAG = 0x20
	PARAMFLAG_FHASCUSTDATA PARAMFLAG = 0x40
)

// [PICTUREATTRIBUTES] enumeration.
//
// [PICTUREATTRIBUTES]: https://learn.microsoft.com/en-us/windows/win32/api/ocidl/ne-ocidl-pictureattributes
type PICATTR uint32

const (
	PICATTR_SCALABLE    PICATTR = 0x01
	PICATTR_TRANSPARENT PICATTR = 0x02
)

// [PICTYPE] constants.
//
// [PICTYPE]: https://learn.microsoft.com/en-us/windows/win32/com/pictype-constants
type PICTYPE int16

const (
	PICTYPE_UNINITIALIZED PICTYPE = -1
	PICTYPE_NONE          PICTYPE = 0
	PICTYPE_BITMAP        PICTYPE = 1
	PICTYPE_METAFILE      PICTYPE = 2
	PICTYPE_ICON          PICTYPE = 3
	PICTYPE_ENHMETAFILE   PICTYPE = 4
)

// [VARENUM] enumeration.
//
// [VARENUM]: https://learn.microsoft.com/en-us/windows/win32/api/wtypes/ne-wtypes-varenum
type VT uint16

const (
	VT_EMPTY            VT = 0      // Nothing.
	VT_NULL             VT = 1      // SQL style NULL.
	VT_I2               VT = 2      // 2 byte signed int.
	VT_I4               VT = 3      // 4 byte signed int.
	VT_R4               VT = 4      // 4 byte real.
	VT_R8               VT = 5      // 8 byte real.
	VT_CY               VT = 6      // Currency.
	VT_DATE             VT = 7      // Date.
	VT_BSTR             VT = 8      // OLE Automation string.
	VT_DISPATCH         VT = 9      // IDispatch pointer.
	VT_ERROR            VT = 10     // SCODE.
	VT_BOOL             VT = 11     // True = -1, False = 0.
	VT_VARIANT          VT = 12     // VARIANT pointer.
	VT_UNKNOWN          VT = 13     // IUnknown pointer.
	VT_DECIMAL          VT = 14     // 16 byte fixed point.
	VT_I1               VT = 16     // Signed char.
	VT_UI1              VT = 17     // Unsigned char.
	VT_UI2              VT = 18     // Unsigned short.
	VT_UI4              VT = 19     // ULONG.
	VT_I8               VT = 20     // Signed 64-bit int.
	VT_UI8              VT = 21     // Unsigned 64-bit int.
	VT_INT              VT = 22     // Signed machine int.
	VT_UINT             VT = 23     // Unsigned machine int.
	VT_VOID             VT = 24     // C style void.
	VT_HRESULT          VT = 25     // Standard return type.
	VT_PTR              VT = 26     // Pointer type.
	VT_SAFEARRAY        VT = 27     // Use VT_ARRAY in VARIANT.
	VT_CARRAY           VT = 28     // C style array.
	VT_USERDEFINED      VT = 29     // User defined type.
	VT_LPSTR            VT = 30     // Null terminated string.
	VT_LPWSTR           VT = 31     // Wide null terminated string.
	VT_RECORD           VT = 36     // User defined type.
	VT_INT_PTR          VT = 37     // Signed machine register size width.
	VT_UINT_PTR         VT = 38     // Unsigned machine register size width.
	VT_FILETIME         VT = 64     // FILETIME.
	VT_BLOB             VT = 65     // Length of prefixed bytes.
	VT_STREAM           VT = 66     // Name of the stream follows.
	VT_STORAGE          VT = 67     // Name of the storage follows.
	VT_STREAMED_OBJECT  VT = 68     // Stream contains an object.
	VT_STORED_OBJECT    VT = 69     // Storage contains an object.
	VT_BLOB_OBJECT      VT = 70     // Blob contains an object.
	VT_CF               VT = 71     // Clipboard format.
	VT_CLSID            VT = 72     // A class ID.
	VT_VERSIONED_STREAM VT = 73     // Stream with a GUID version.
	VT_BSTR_BLOB        VT = 0xfff  // Reserved for system use.
	VT_VECTOR           VT = 0x1000 // Simple counted array.
	VT_ARRAY            VT = 0x2000 // SAFEARRAY pointer.
	VT_BYREF            VT = 0x4000 // Void pointer for local use.
	VT_RESERVED         VT = 0x8000
	VT_ILLEGAL          VT = 0xffff
	VT_ILLEGALMASKED    VT = 0xfff
	VT_TYPEMASK         VT = 0xfff
)

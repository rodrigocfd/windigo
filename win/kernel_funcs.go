//go:build windows

package win

import (
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/internal/dll"
	"github.com/rodrigocfd/windigo/internal/utl"
	"github.com/rodrigocfd/windigo/wstr"
)

// [AddConsoleAlias] function.
//
// [AddConsoleAlias]: https://learn.microsoft.com/en-us/windows/console/addconsolealias
func AddConsoleAlias(source, target, exeName string) error {
	var wSource, wTarget, wExeName wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_AddConsoleAliasW, "AddConsoleAliasW"),
		uintptr(wSource.EmptyIsNil(source)),
		uintptr(wTarget.EmptyIsNil(target)),
		uintptr(wExeName.EmptyIsNil(exeName)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _kernel_AddConsoleAliasW *syscall.Proc

// [AllocConsole] function.
//
// [AllocConsole]: https://learn.microsoft.com/en-us/windows/console/allocconsole
func AllocConsole() error {
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_AllocConsole, "AllocConsole"))
	return utl.ZeroAsGetLastError(ret, err)
}

var _kernel_AllocConsole *syscall.Proc

// [AreFileApisANSI] function.
//
// [AreFileApisANSI]: https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-arefileapisansi
func AreFileApisANSI() bool {
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_AreFileApisANSI, "AreFileApisANSI"))
	return ret != 0
}

var _kernel_AreFileApisANSI *syscall.Proc

// [AttachConsole] function.
//
// [AttachConsole]: https://learn.microsoft.com/en-us/windows/console/attachconsole
func AttachConsole(processId int) error {
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_AttachConsole, "AttachConsole"),
		uintptr(uint32(processId)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _kernel_AttachConsole *syscall.Proc

// [CompareFileTime] function.
//
// [CompareFileTime]: https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-comparefiletime
func CompareFileTime(pFt1, pFt2 *FILETIME) int {
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_CompareFileTime, "CompareFileTime"),
		uintptr(unsafe.Pointer(pFt1)),
		uintptr(unsafe.Pointer(pFt2)))
	return int(int32(ret))
}

var _kernel_CompareFileTime *syscall.Proc

// [CopyFile] function.
//
// [CopyFile]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-copyfilew
func CopyFile(existingFile, newFile string, failIfExists bool) error {
	var wExistingFile, wNewFile wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_CopyFileW, "CopyFileW"),
		uintptr(wExistingFile.EmptyIsNil(existingFile)),
		uintptr(wNewFile.EmptyIsNil(newFile)),
		utl.BoolToUintptr(failIfExists))
	return utl.ZeroAsGetLastError(ret, err)
}

var _kernel_CopyFileW *syscall.Proc

// [CreateDirectory] function.
//
// [CreateDirectory]: https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-createdirectoryw
func CreateDirectory(pathName string, pSecurityAttributes *SECURITY_ATTRIBUTES) error {
	var wPathName wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_CreateDirectoryW, "CreateDirectoryW"),
		uintptr(wPathName.EmptyIsNil(pathName)),
		uintptr(unsafe.Pointer(pSecurityAttributes)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _kernel_CreateDirectoryW *syscall.Proc

// [CreateProcess] function.
//
// ⚠️ You must defer [HPROCESS.CloseHandle] and [HTHREAD.CloseHandle] on
// HProcess and HThread members returned in [PROCESS_INFORMATION].
//
// Example:
//
//	var si win.STARTUPINFO
//	si.SetCb()
//
//	pi, _ := win.CreateProcess(
//		"C:\\Windows\\notepad.exe",
//		"",
//		nil,
//		nil,
//		false,
//		co.CREATE_NONE,
//		map[string]string{
//			"FOO": "bar",
//			"BAZ": "44",
//		},
//		"",
//		&si,
//	)
//
//	defer pi.HProcess.CloseHandle()
//	defer pi.HThread.CloseHandle()
//
// [CreateProcess]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-createprocessw
func CreateProcess(
	applicationName, commandLine string,
	pProcessAttributes, pThreadAttributes *SECURITY_ATTRIBUTES,
	inheritHandles bool,
	creationFlags co.CREATE,
	environment map[string]string,
	currentDirectory string,
	pStartupInfo *STARTUPINFO,
) (PROCESS_INFORMATION, error) {
	var wApplicationName, wCommandLine, wCurrentDirectory wstr.BufEncoder
	var pi PROCESS_INFORMATION

	var pEnvironment *uint16
	if len(environment) > 0 {
		envStrs := make([]string, 0, len(environment))
		for k, v := range environment {
			envStrs = append(envStrs, k+"="+v) // concat key=value for each env var
		}
		pEnvironment = wstr.EncodeArrToPtr(envStrs...)
	}

	if pStartupInfo != nil {
		pStartupInfo.SetCb() // safety
	}

	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_CreateProcessW, "CreateProcessW"),
		uintptr(wApplicationName.EmptyIsNil(applicationName)),
		uintptr(wCommandLine.EmptyIsNil(commandLine)),
		uintptr(unsafe.Pointer(pProcessAttributes)),
		uintptr(unsafe.Pointer(pThreadAttributes)),
		utl.BoolToUintptr(inheritHandles),
		uintptr(creationFlags|co.CREATE_UNICODE_ENVIRONMENT), // env strings are always UTF-16
		uintptr(unsafe.Pointer(pEnvironment)),
		uintptr(wCurrentDirectory.EmptyIsNil(currentDirectory)),
		uintptr(unsafe.Pointer(pStartupInfo)),
		uintptr(unsafe.Pointer(&pi)))
	if ret == 0 {
		return PROCESS_INFORMATION{}, co.ERROR(err)
	}
	return pi, nil
}

var _kernel_CreateProcessW *syscall.Proc

// [DeactivateActCtx] function.
//
// Cookie is returned by [HACTCTX.ActivateActCtx].
//
// [DeactivateActCtx]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-deactivateactctx
func DeactivateActCtx(flags co.DEACTIVATE_ACTCTX, cookie int) error {
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_DeactivateActCtx, "DeactivateActCtx"),
		uintptr(flags),
		uintptr(cookie))
	return utl.ZeroAsGetLastError(ret, err)
}

var _kernel_DeactivateActCtx *syscall.Proc

// [DeleteFile] function.
//
// [DeleteFile]: https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-deletefilew
func DeleteFile(fileName string) error {
	var wFileName wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_DeleteFileW, "DeleteFileW"),
		uintptr(wFileName.EmptyIsNil(fileName)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _kernel_DeleteFileW *syscall.Proc

// [ExitProcess] function.
//
// [ExitProcess]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-exitprocess
func ExitProcess(exitCode uint32) {
	_, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_ExitProcess, "ExitProcess"),
		uintptr(exitCode))
}

var _kernel_ExitProcess *syscall.Proc

// [ExpandEnvironmentStrings] function.
//
// [ExpandEnvironmentStrings]: https://learn.microsoft.com/en-us/windows/win32/api/processenv/nf-processenv-expandenvironmentstringsw
func ExpandEnvironmentStrings(s string) (string, error) {
	var wS wstr.BufEncoder
	pS := wS.AllowEmpty(s)

	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_ExpandEnvironmentStringsW, "ExpandEnvironmentStringsW"),
		uintptr(pS),
		0, 0) // 1st call to retrieve the required length
	if ret == 0 {
		return "", co.ERROR(err)
	}

	szBuf := int(ret) // includes terminating null
	var wBuf wstr.BufDecoder

	for {
		wBuf.AllocAndZero(szBuf)

		ret, _, err = syscall.SyscallN(
			dll.Kernel.Load(&_kernel_ExpandEnvironmentStringsW, "ExpandEnvironmentStringsW"),
			uintptr(pS),
			uintptr(wBuf.Ptr()),
			uintptr(uint32(szBuf)))
		if ret == 0 {
			return "", co.ERROR(err)
		}
		required := int(ret) // plus terminating null count

		if required <= szBuf {
			return wBuf.String(), nil
		}

		szBuf = required // set new buffer size to try again
	}
}

var _kernel_ExpandEnvironmentStringsW *syscall.Proc

// [FileTimeToSystemTime] function.
//
// Example:
//
//	ftUtc := win.GetSystemTimeAsFileTime()
//	stUtc := win.FileTimeToSystemTime(&ftUtc)
//
// [FileTimeToSystemTime]: https://learn.microsoft.com/en-us/windows/win32/api/timezoneapi/nf-timezoneapi-filetimetosystemtime
func FileTimeToSystemTime(pFt *FILETIME) (SYSTEMTIME, error) {
	var st SYSTEMTIME
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_FileTimeToSystemTime, "FileTimeToSystemTime"),
		uintptr(unsafe.Pointer(pFt)),
		uintptr(unsafe.Pointer(&st)))
	if ret == 0 {
		return SYSTEMTIME{}, co.ERROR(err)
	}
	return st, nil
}

var _kernel_FileTimeToSystemTime *syscall.Proc

// [FlushProcessWriteBuffers] function.
//
// [FlushProcessWriteBuffers]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-flushprocesswritebuffers
func FlushProcessWriteBuffers() {
	_, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_FlushProcessWriteBuffers, "FlushProcessWriteBuffers"))
}

var _kernel_FlushProcessWriteBuffers *syscall.Proc

// [FreeConsole] function.
//
// [FreeConsole]: https://learn.microsoft.com/en-us/windows/console/freeconsole
func FreeConsole() error {
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_FreeConsole, "FreeConsole"))
	return utl.ZeroAsGetLastError(ret, err)
}

var _kernel_FreeConsole *syscall.Proc

// [GetActiveProcessorCount] function.
//
// For ALL_PROCESSOR_GROUPS, pass 0xffff.
//
// Panics if groupNumber is negative.
//
// [GetActiveProcessorCount]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-getactiveprocessorcount
func GetActiveProcessorCount(groupNumber int) (int, error) {
	utl.PanicNeg(groupNumber)
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetActiveProcessorCount, "GetActiveProcessorCount"),
		uintptr(uint16(groupNumber)))
	if ret == 0 {
		return 0, co.ERROR(err)
	}
	return int(uint32(ret)), nil
}

var _kernel_GetActiveProcessorCount *syscall.Proc

// [GetActiveProcessorGroupCount] function.
//
// [GetActiveProcessorGroupCount]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-getactiveprocessorgroupcount
func GetActiveProcessorGroupCount() (int, error) {
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetActiveProcessorGroupCount, "GetActiveProcessorGroupCount"))
	if ret == 0 {
		return 0, co.ERROR_UNIDENTIFIED_ERROR
	}
	return int(uint16(ret)), nil
}

var _kernel_GetActiveProcessorGroupCount *syscall.Proc

// [GetCommandLine] function.
//
// [GetCommandLine]: https://learn.microsoft.com/en-us/windows/win32/api/processenv/nf-processenv-getcommandlinew
func GetCommandLine() string {
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCommandLineW, "GetCommandLineW"))
	return wstr.DecodePtr((*uint16)(unsafe.Pointer(ret)))
}

var _kernel_GetCommandLineW *syscall.Proc

// [GetCurrentPackageFamilyName] function.
//
// [GetCurrentPackageFamilyName]: https://learn.microsoft.com/en-us/windows/win32/api/appmodel/nf-appmodel-getcurrentpackagefamilyname
func GetCurrentPackageFamilyName() (string, error) {
	var szBuf uint32
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCurrentPackageFamilyName, "GetCurrentPackageFamilyName"),
		uintptr(unsafe.Pointer(&szBuf)),
		0)
	if wErr := co.ERROR(ret); wErr != co.ERROR_INSUFFICIENT_BUFFER {
		return "", wErr
	}

	buf := make([]uint16, szBuf)
	ret, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCurrentPackageFamilyName, "GetCurrentPackageFamilyName"),
		uintptr(unsafe.Pointer(&szBuf)),
		uintptr(unsafe.Pointer(&buf[0])))
	if wErr := co.ERROR(ret); wErr != co.ERROR_SUCCESS {
		return "", wErr
	}
	return wstr.DecodeSlice(buf[:]), nil
}

var _kernel_GetCurrentPackageFamilyName *syscall.Proc

// [GetCurrentPackageFullName] function.
//
// [GetCurrentPackageFullName]: https://learn.microsoft.com/en-us/windows/win32/api/appmodel/nf-appmodel-getcurrentpackagefullname
func GetCurrentPackageFullName() (string, error) {
	var szBuf uint32
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCurrentPackageFullName, "GetCurrentPackageFullName"),
		uintptr(unsafe.Pointer(&szBuf)),
		0)
	if wErr := co.ERROR(ret); wErr != co.ERROR_INSUFFICIENT_BUFFER {
		return "", wErr
	}

	buf := make([]uint16, szBuf)
	ret, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCurrentPackageFullName, "GetCurrentPackageFullName"),
		uintptr(unsafe.Pointer(&szBuf)),
		uintptr(unsafe.Pointer(&buf[0])))
	if wErr := co.ERROR(ret); wErr != co.ERROR_SUCCESS {
		return "", wErr
	}
	return wstr.DecodeSlice(buf[:]), nil
}

var _kernel_GetCurrentPackageFullName *syscall.Proc

// [GetCurrentPackageId] function.
//
// [GetCurrentPackageId]: https://learn.microsoft.com/en-us/windows/win32/api/appmodel/nf-appmodel-getcurrentpackageid
func GetCurrentPackageId() (*PACKAGE_ID, error) {
	var szBuf uint32
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCurrentPackageId, "GetCurrentPackageId"),
		uintptr(unsafe.Pointer(&szBuf)),
		0)
	if wErr := co.ERROR(ret); wErr != co.ERROR_INSUFFICIENT_BUFFER {
		return nil, wErr
	}

	buf := make([]byte, szBuf)
	ret, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCurrentPackageId, "GetCurrentPackageId"),
		uintptr(unsafe.Pointer(&szBuf)),
		uintptr(unsafe.Pointer(&buf[0])))
	if wErr := co.ERROR(ret); wErr != co.ERROR_SUCCESS {
		return nil, wErr
	}
	return (*PACKAGE_ID)(unsafe.Pointer(&buf[0])), nil
}

var _kernel_GetCurrentPackageId *syscall.Proc

// [GetCurrentPackagePath] function.
//
// [GetCurrentPackagePath]: https://learn.microsoft.com/en-us/windows/win32/api/appmodel/nf-appmodel-getcurrentpackagepath
func GetCurrentPackagePath() (string, error) {
	var szBuf uint32
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCurrentPackagePath, "GetCurrentPackagePath"),
		uintptr(unsafe.Pointer(&szBuf)),
		0)
	if wErr := co.ERROR(ret); wErr != co.ERROR_INSUFFICIENT_BUFFER {
		return "", wErr
	}

	buf := make([]uint16, szBuf)
	ret, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCurrentPackagePath, "GetCurrentPackagePath"),
		uintptr(unsafe.Pointer(&szBuf)),
		uintptr(unsafe.Pointer(&buf[0])))
	if wErr := co.ERROR(ret); wErr != co.ERROR_SUCCESS {
		return "", wErr
	}
	return wstr.DecodeSlice(buf[:]), nil
}

var _kernel_GetCurrentPackagePath *syscall.Proc

// [GetCurrentPackagePath2] function.
//
// [GetCurrentPackagePath2]: https://learn.microsoft.com/en-us/windows/win32/api/appmodel/nf-appmodel-getcurrentpackagepath2
func GetCurrentPackagePath2(packagePathType co.PACKAGE_PATH_TYPE) (string, error) {
	var szBuf uint32
	ret, _, _ := syscall.SyscallN(
		dll.Kernelbase.Load(&_kernelbase_GetCurrentPackagePath2, "GetCurrentPackagePath2"),
		uintptr(packagePathType),
		uintptr(unsafe.Pointer(&szBuf)),
		0)
	if wErr := co.ERROR(ret); wErr != co.ERROR_INSUFFICIENT_BUFFER {
		return "", wErr
	}

	buf := make([]uint16, szBuf)
	ret, _, _ = syscall.SyscallN(
		dll.Kernelbase.Load(&_kernelbase_GetCurrentPackagePath2, "GetCurrentPackagePath2"),
		uintptr(packagePathType),
		uintptr(unsafe.Pointer(&szBuf)),
		uintptr(unsafe.Pointer(&buf[0])))
	if wErr := co.ERROR(ret); wErr != co.ERROR_SUCCESS {
		return "", wErr
	}
	return wstr.DecodeSlice(buf[:]), nil
}

var _kernelbase_GetCurrentPackagePath2 *syscall.Proc

// [GetCurrentProcessId] function.
//
// [GetCurrentProcessId]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getcurrentprocessid
func GetCurrentProcessId() uint32 {
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCurrentProcessId, "GetCurrentProcessId"))
	return uint32(ret)
}

var _kernel_GetCurrentProcessId *syscall.Proc

// [GetCurrentProcessorNumber] function.
//
// [GetCurrentProcessorNumber]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getcurrentprocessornumber
func GetCurrentProcessorNumber() int {
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCurrentProcessorNumber, "GetCurrentProcessorNumber"))
	return int(uint16(ret))
}

var _kernel_GetCurrentProcessorNumber *syscall.Proc

// [GetCurrentProcessorNumberEx] function.
//
// [GetCurrentProcessorNumberEx]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getcurrentprocessornumberex
func GetCurrentProcessorNumberEx() PROCESSOR_NUMBER {
	var pn PROCESSOR_NUMBER
	_, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCurrentProcessorNumberEx, "GetCurrentProcessorNumberEx"),
		uintptr(unsafe.Pointer(&pn)))
	return pn
}

var _kernel_GetCurrentProcessorNumberEx *syscall.Proc

// [GetCurrentThreadId] function.
//
// [GetCurrentThreadId]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getcurrentthreadid
func GetCurrentThreadId() uint32 {
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetCurrentThreadId, "GetCurrentThreadId"))
	return uint32(ret)
}

var _kernel_GetCurrentThreadId *syscall.Proc

// [GetEnvironmentStrings] function.
//
// [FreeEnvironmentStrings] is automatically called after the data retrieval.
//
// [GetEnvironmentStrings]: https://learn.microsoft.com/en-us/windows/win32/api/processenv/nf-processenv-getenvironmentstringsw
// [FreeEnvironmentStrings]: https://learn.microsoft.com/en-us/windows/win32/api/processenv/nf-processenv-freeenvironmentstringsw
func GetEnvironmentStrings() (map[string]string, error) {
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetEnvironmentStringsW, "GetEnvironmentStringsW"))
	if ret == 0 {
		return nil, co.ERROR_NOT_CAPABLE
	}
	rawEntries := wstr.DecodeArrPtr((*uint16)(unsafe.Pointer(ret)))

	ret, _, _ = syscall.SyscallN( // free right away
		dll.Kernel.Load(&_kernel_FreeEnvironmentStringsW, "FreeEnvironmentStringsW"),
		ret)
	if ret == 0 {
		return nil, co.ERROR_NOT_CAPABLE
	}

	mapEntries := make(map[string]string, len(rawEntries))
	for _, entry := range rawEntries {
		keyVal := strings.SplitN(entry, "=", 2)
		mapEntries[keyVal[0]] = keyVal[1]
	}
	return mapEntries, nil
}

var _kernel_GetEnvironmentStringsW *syscall.Proc
var _kernel_FreeEnvironmentStringsW *syscall.Proc

// [GetFileAttributes] function.
//
// [GetFileAttributes]: https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-getfileattributesw
func GetFileAttributes(fileName string) (co.FILE_ATTRIBUTE, error) {
	var wFileName wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetFileAttributesW, "GetFileAttributesW"),
		uintptr(wFileName.EmptyIsNil(fileName)))

	if retAttr := co.FILE_ATTRIBUTE(ret); retAttr == co.FILE_ATTRIBUTE_INVALID {
		return retAttr, co.ERROR(err) // err is extended error information
	} else {
		return retAttr, nil
	}
}

var _kernel_GetFileAttributesW *syscall.Proc

// [GetFirmwareEnvironmentVariableEx] function.
//
// The initial buffer size is 32 bytes, and doubles each iteration until there
// is enough room for the returned data. If sizeHint is greater than zero, it
// overrides the initial value.
//
// [GetFirmwareEnvironmentVariableEx]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-getfirmwareenvironmentvariableexw
func GetFirmwareEnvironmentVariableEx(
	name string,
	pGuid *co.GUID,
	sizeHint int,
) ([]byte, co.VARIABLE_ATTR, error) {
	var wName, wGuid wstr.BufEncoder
	var attr co.VARIABLE_ATTR
	var buf []byte
	strGuid := fmt.Sprintf("{%s}", pGuid.String())

	bufSz := 32
	if sizeHint > 0 {
		bufSz = sizeHint
	}

	for {
		buf = make([]byte, bufSz)
		ret, _, err := syscall.SyscallN(
			dll.Kernel.Load(&_kernel_GetFirmwareEnvironmentVariableExW, "GetFirmwareEnvironmentVariableExW"),
			uintptr(wName.AllowEmpty(name)),
			uintptr(wGuid.AllowEmpty(strGuid)),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(uint32(bufSz)),
			uintptr(unsafe.Pointer(&attr)))
		if ret == 0 {
			if wErr := co.ERROR(err); wErr == co.ERROR_INSUFFICIENT_BUFFER {
				bufSz *= 2 // double the buffer size to try again
			} else {
				return nil, co.VARIABLE_ATTR(0), wErr
			}
		} else {
			buf = buf[:ret]
			return buf, attr, nil
		}
	}
}

var _kernel_GetFirmwareEnvironmentVariableExW *syscall.Proc

// [GetLocalTime] function.
//
// [GetLocalTime]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getlocaltime
func GetLocalTime() SYSTEMTIME {
	var st SYSTEMTIME
	_, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetLocalTime, "GetLocalTime"),
		uintptr(unsafe.Pointer(&st)))
	return st
}

var _kernel_GetLocalTime *syscall.Proc

// [GetLongPathName] function.
//
// [GetLongPathName]: https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-getlongpathnamew
func GetLongPathName(shortPath string) (string, error) {
	var wShortPath wstr.BufEncoder

	var wBuf wstr.BufDecoder
	wBuf.Alloc(wstr.BUF_MAX)

	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetLongPathNameW, "GetLongPathNameW"),
		uintptr(wShortPath.AllowEmpty(shortPath)),
		uintptr(wBuf.Ptr()),
		uintptr(uint32(wBuf.Len())))
	if ret == 0 {
		return "", co.ERROR(err)
	}
	return wBuf.String(), nil
}

var _kernel_GetLongPathNameW *syscall.Proc

// [GetNumberOfConsoleMouseButtons] function.
//
// [GetNumberOfConsoleMouseButtons]: https://learn.microsoft.com/en-us/windows/console/getnumberofconsolemousebuttons
func GetNumberOfConsoleMouseButtons() (int, error) {
	var numberOfMouseButtons uint32
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetNumberOfConsoleMouseButtons, "GetNumberOfConsoleMouseButtons"),
		uintptr(unsafe.Pointer(&numberOfMouseButtons)))
	if ret == 0 {
		return 0, co.ERROR(err)
	}
	return int(numberOfMouseButtons), nil
}

var _kernel_GetNumberOfConsoleMouseButtons *syscall.Proc

// [GetStartupInfo] function.
//
// [GetStartupInfo]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getstartupinfow
func GetStartupInfo() STARTUPINFO {
	var si STARTUPINFO
	si.SetCb()

	_, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetStartupInfoW, "GetStartupInfoW"),
		uintptr(unsafe.Pointer(&si)))
	return si
}

var _kernel_GetStartupInfoW *syscall.Proc

// [GetSystemTime] function.
//
// [GetSystemTime]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getsystemtime
func GetSystemTime() SYSTEMTIME {
	var st SYSTEMTIME
	_, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetSystemTime, "GetSystemTime"),
		uintptr(unsafe.Pointer(&st)))
	return st
}

var _kernel_GetSystemTime *syscall.Proc

// [GetSystemTimeAsFileTime] function.
//
// [GetSystemTimeAsFileTime]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getsystemtimeasfiletime
func GetSystemTimeAsFileTime() FILETIME {
	var ft FILETIME
	_, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetSystemTimeAsFileTime, "GetSystemTimeAsFileTime"),
		uintptr(unsafe.Pointer(&ft)))
	return ft
}

var _kernel_GetSystemTimeAsFileTime *syscall.Proc

// [GetSystemTimePreciseAsFileTime] function.
//
// [GetSystemTimePreciseAsFileTime]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getsystemtimepreciseasfiletime
func GetSystemTimePreciseAsFileTime() FILETIME {
	var ft FILETIME
	_, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetSystemTimePreciseAsFileTime, "GetSystemTimePreciseAsFileTime"),
		uintptr(unsafe.Pointer(&ft)))
	return ft
}

var _kernel_GetSystemTimePreciseAsFileTime *syscall.Proc

// [GetTempPath] function.
//
// [GetTempPath]: https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-gettemppathw
func GetTempPath() (string, error) {
	var wBuf wstr.BufDecoder
	wBuf.Alloc(wstr.BUF_MAX)

	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetTempPathW, "GetTempPathW"),
		uintptr(uint32(wBuf.Len())),
		uintptr(wBuf.Ptr()))
	if ret == 0 {
		return "", co.ERROR(err)
	}
	return wBuf.String(), nil
}

var _kernel_GetTempPathW *syscall.Proc

// [GetTimeZoneInformation] function.
//
// [GetTimeZoneInformation]: https://learn.microsoft.com/en-us/windows/win32/api/timezoneapi/nf-timezoneapi-gettimezoneinformation
func GetTimeZoneInformation() (TIME_ZONE_INFORMATION, co.TIME_ZONE_ID, error) {
	var tzi TIME_ZONE_INFORMATION
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetTimeZoneInformation, "GetTimeZoneInformation"),
		uintptr(unsafe.Pointer(&tzi)))
	if ret == utl.TIME_ZONE_INVALID {
		return TIME_ZONE_INFORMATION{}, co.TIME_ZONE_ID(0), co.ERROR(err)
	}
	return tzi, co.TIME_ZONE_ID(ret), nil
}

var _kernel_GetTimeZoneInformation *syscall.Proc

// [GetSystemInfo] function.
//
// [GetSystemInfo]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getsysteminfo
func GetSystemInfo() SYSTEM_INFO {
	var si SYSTEM_INFO
	_, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GetSystemInfo, "GetSystemInfo"),
		uintptr(unsafe.Pointer(&si)))
	return si
}

var _kernel_GetSystemInfo *syscall.Proc

// [GlobalMemoryStatusEx] function.
//
// Example:
//
//	msex, _ := win.GlobalMemoryStatusEx()
//	fmt.Printf("Total memory: %s, free: %s\n",
//		wstr.FmtBytes(int(msex.TotalPhys)),
//		wstr.FmtBytes(int(msex.AvailPhys)))
//
// [GlobalMemoryStatusEx]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-globalmemorystatusex
func GlobalMemoryStatusEx() (MEMORYSTATUSEX, error) {
	var ms MEMORYSTATUSEX
	ms.SetDwLength()

	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_GlobalMemoryStatusEx, "GlobalMemoryStatusEx"),
		uintptr(unsafe.Pointer(&ms)))
	if ret == 0 {
		return MEMORYSTATUSEX{}, co.ERROR(err)
	}
	return ms, nil
}

var _kernel_GlobalMemoryStatusEx *syscall.Proc

// [IsWindows10OrGreater] function.
//
// Panics on error.
//
// [IsWindows10OrGreater]: https://learn.microsoft.com/en-us/windows/win32/api/versionhelpers/nf-versionhelpers-iswindows10orgreater
func IsWindows10OrGreater() bool {
	ret, err := IsWindowsVersionOrGreater(
		uint32(HIBYTE(uint16(co.WIN32_WINNT_WINTHRESHOLD))),
		uint32(LOBYTE(uint16(co.WIN32_WINNT_WINTHRESHOLD))),
		0)
	if err != nil {
		panic(err)
	}
	return ret
}

// [IsWindows7OrGreater] function.
//
// Panics on error.
//
// [IsWindows7OrGreater]: https://learn.microsoft.com/en-us/windows/win32/api/versionhelpers/nf-versionhelpers-iswindows7orgreater
func IsWindows7OrGreater() bool {
	ret, err := IsWindowsVersionOrGreater(
		uint32(HIBYTE(uint16(co.WIN32_WINNT_WIN7))),
		uint32(LOBYTE(uint16(co.WIN32_WINNT_WIN7))),
		0)
	if err != nil {
		panic(err)
	}
	return ret
}

// [IsWindows8OrGreater] function.
//
// Panics on error.
//
// [IsWindows8OrGreater]: https://learn.microsoft.com/en-us/windows/win32/api/versionhelpers/nf-versionhelpers-iswindows8orgreater
func IsWindows8OrGreater() bool {
	ret, err := IsWindowsVersionOrGreater(
		uint32(HIBYTE(uint16(co.WIN32_WINNT_WIN8))),
		uint32(LOBYTE(uint16(co.WIN32_WINNT_WIN8))),
		0)
	if err != nil {
		panic(err)
	}
	return ret
}

// [IsWindows8Point1OrGreater] function.
//
// Panics on error.
//
// [IsWindows8Point1OrGreater]: https://learn.microsoft.com/en-us/windows/win32/api/versionhelpers/nf-versionhelpers-iswindows8point1orgreater
func IsWindows8Point1OrGreater() bool {
	ret, err := IsWindowsVersionOrGreater(
		uint32(HIBYTE(uint16(co.WIN32_WINNT_WINBLUE))),
		uint32(LOBYTE(uint16(co.WIN32_WINNT_WINBLUE))),
		0)
	if err != nil {
		panic(err)
	}
	return ret
}

// [IsWindowsVistaOrGreater] function.
//
// Panics on error.
//
// [IsWindowsVistaOrGreater]: https://learn.microsoft.com/en-us/windows/win32/api/versionhelpers/nf-versionhelpers-iswindowsvistaorgreater
func IsWindowsVistaOrGreater() bool {
	ret, err := IsWindowsVersionOrGreater(
		uint32(HIBYTE(uint16(co.WIN32_WINNT_VISTA))),
		uint32(LOBYTE(uint16(co.WIN32_WINNT_VISTA))),
		0)
	if err != nil {
		panic(err)
	}
	return ret
}

// [IsWindowsXpOrGreater] function.
//
// Panics on error.
//
// [IsWindowsXpOrGreater]: https://learn.microsoft.com/en-us/windows/win32/api/versionhelpers/nf-versionhelpers-iswindowsxporgreater
func IsWindowsXpOrGreater() bool {
	ret, err := IsWindowsVersionOrGreater(
		uint32(HIBYTE(uint16(co.WIN32_WINNT_WINXP))),
		uint32(LOBYTE(uint16(co.WIN32_WINNT_WINXP))),
		0)
	if err != nil {
		panic(err)
	}
	return ret
}

// [IsWindowsVersionOrGreater] function.
//
// [IsWindowsVersionOrGreater]: https://learn.microsoft.com/en-us/windows/win32/api/versionhelpers/nf-versionhelpers-iswindowsversionorgreater
func IsWindowsVersionOrGreater(majorVersion, minorVersion uint32, servicePackMajor uint16) (bool, error) {
	ovi := OSVERSIONINFOEX{
		DwMajorVersion:    majorVersion,
		DwMinorVersion:    minorVersion,
		WServicePackMajor: servicePackMajor,
	}
	ovi.SetDwOsVersionInfoSize()

	conditionMask := VerSetConditionMask(
		VerSetConditionMask(
			VerSetConditionMask(0, co.VER_MAJORVERSION, co.VER_COND_GREATER_EQUAL),
			co.VER_MINORVERSION, co.VER_COND_GREATER_EQUAL),
		co.VER_SERVICEPACKMAJOR, co.VER_COND_GREATER_EQUAL)

	ret, err := VerifyVersionInfo(&ovi,
		co.VER_MAJORVERSION|co.VER_MINORVERSION|co.VER_SERVICEPACKMAJOR,
		conditionMask)
	if err != nil {
		return false, err
	}
	return ret, nil
}

// [HIBYTE] macro.
//
// [HIBYTE]: https://learn.microsoft.com/en-us/previous-versions/windows/desktop/legacy/ms632656(v=vs.85)
func HIBYTE(val uint16) uint8 {
	_, hi := utl.Break16(val)
	return hi
}

// [HIWORD] macro.
//
// [HIWORD]: https://learn.microsoft.com/en-us/previous-versions/windows/desktop/legacy/ms632657(v=vs.85)
func HIWORD(val uint32) uint16 {
	_, hi := utl.Break32(val)
	return hi
}

// [LOBYTE] macro.
//
// [LOBYTE]: https://learn.microsoft.com/en-us/previous-versions/windows/desktop/legacy/ms632658(v=vs.85)
func LOBYTE(val uint16) uint8 {
	lo, _ := utl.Break16(val)
	return lo
}

// [LOWORD] macro.
//
// [LOWORD]: https://learn.microsoft.com/en-us/previous-versions/windows/desktop/legacy/ms632659(v=vs.85)
func LOWORD(val uint32) uint16 {
	lo, _ := utl.Break32(val)
	return lo
}

// [MAKELONG] macro.
//
// [MAKELONG]: https://learn.microsoft.com/en-us/previous-versions/windows/desktop/legacy/ms632660(v=vs.85)
func MAKELONG(lo, hi uint16) uint32 {
	return utl.Make32(lo, hi)
}

// [MAKEWORD] macro.
//
// [MAKEWORD]: https://learn.microsoft.com/en-us/previous-versions/windows/desktop/legacy/ms632663(v=vs.85)
func MAKEWORD(lo, hi uint8) uint16 {
	return utl.Make16(lo, hi)
}

// [QueryPerformanceCounter] function.
//
// Example:
//
//	freq, _ := win.QueryPerformanceFrequency()
//	startTicks, _ := win.QueryPerformanceCounter()
//
//	win.Sleep(1 * time.Second)
//
//	endTicks, _ := win.QueryPerformanceCounter()
//
//	elapsedTicks := endTicks - startTicks
//	microseconds := elapsedTicks * 1_000_000 / freq
//	println("Milliseconds:", microseconds/1000)
//
// [QueryPerformanceCounter]: https://learn.microsoft.com/en-us/windows/win32/api/profileapi/nf-profileapi-queryperformancecounter
func QueryPerformanceCounter() (int64, error) {
	var perfCount int64
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_QueryPerformanceCounter, "QueryPerformanceCounter"),
		uintptr(unsafe.Pointer(&perfCount)))
	if ret == 0 {
		return 0, co.ERROR(err)
	}
	return perfCount, nil
}

var _kernel_QueryPerformanceCounter *syscall.Proc

// [QueryPerformanceFrequency] function.
//
// [QueryPerformanceFrequency]: https://learn.microsoft.com/en-us/windows/win32/api/profileapi/nf-profileapi-queryperformancefrequency
func QueryPerformanceFrequency() (int64, error) {
	var freq int64
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_QueryPerformanceFrequency, "QueryPerformanceFrequency"),
		uintptr(unsafe.Pointer(&freq)))
	if ret == 0 {
		return 0, co.ERROR(err)
	}
	return freq, nil
}

var _kernel_QueryPerformanceFrequency *syscall.Proc

// [RemoveDirectory] function.
//
// [RemoveDirectory]: https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-removedirectoryw
func RemoveDirectory(pathName string) error {
	var wPathName wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_RemoveDirectoryW, "RemoveDirectoryW"),
		uintptr(wPathName.EmptyIsNil(pathName)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _kernel_RemoveDirectoryW *syscall.Proc

// [SetConsoleTitle] function.
//
// [SetConsoleTitle]: https://learn.microsoft.com/en-us/windows/console/setconsoletitle
func SetConsoleTitle(title string) error {
	var wTitle wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_SetConsoleTitleW, "SetConsoleTitleW"),
		uintptr(wTitle.EmptyIsNil(title)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _kernel_SetConsoleTitleW *syscall.Proc

// [SetCurrentDirectory] function.
//
// [SetCurrentDirectory]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-setcurrentdirectory
func SetCurrentDirectory(pathName string) error {
	var wPathName wstr.BufEncoder
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_SetCurrentDirectoryW, "SetCurrentDirectoryW"),
		uintptr(wPathName.EmptyIsNil(pathName)))
	return utl.ZeroAsGetLastError(ret, err)
}

var _kernel_SetCurrentDirectoryW *syscall.Proc

// [SetFileApisToANSI] function.
//
// [SetFileApisToANSI]: https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-setfileapistoansi
func SetFileApisToANSI() {
	_, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_SetFileApisToANSI, "SetFileApisToANSI"))
}

var _kernel_SetFileApisToANSI *syscall.Proc

// [SetFileApisToOEM] function.
//
// [SetFileApisToOEM]: https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-setfileapistooem
func SetFileApisToOEM() {
	_, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_SetFileApisToOEM, "SetFileApisToOEM"))
}

var _kernel_SetFileApisToOEM *syscall.Proc

// [SetThreadExecutionState] function.
//
// [SetThreadExecutionState]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-setthreadexecutionstate
func SetThreadExecutionState(esFlags co.EXS) (co.EXS, error) {
	ret, _, _ := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_SetThreadExecutionState, "SetThreadExecutionState"),
		uintptr(esFlags))
	if ret == 0 {
		return co.EXS(0), co.ERROR_UNIDENTIFIED_ERROR
	}
	return co.EXS(ret), nil
}

var _kernel_SetThreadExecutionState *syscall.Proc

// [Sleep] function.
//
// Example:
//
//	win.Sleep(5 * time.Second)
//
// [Sleep]: https://learn.microsoft.com/en-us/windows/win32/api/synchapi/nf-synchapi-sleep
func Sleep(duration time.Duration) {
	_, _, _ = syscall.SyscallN(
		dll.Kernel.Load(&_kernel_Sleep, "Sleep"),
		uintptr(uint32(duration.Milliseconds())))
}

var _kernel_Sleep *syscall.Proc

// [SystemTimeToFileTime] function.
//
// Example:
//
//	stUtc := win.GetSystemTime()
//	ftUtc := win.SystemTimeToFileTime(&stUtc)
//
// [SystemTimeToFileTime]: https://learn.microsoft.com/en-us/windows/win32/api/timezoneapi/nf-timezoneapi-systemtimetofiletime
func SystemTimeToFileTime(pSt *SYSTEMTIME) (FILETIME, error) {
	var ft FILETIME
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_SystemTimeToFileTime, "SystemTimeToFileTime"),
		uintptr(unsafe.Pointer(pSt)),
		uintptr(unsafe.Pointer(&ft)))
	if ret == 0 {
		return FILETIME{}, co.ERROR(err)
	}
	return ft, nil
}

var _kernel_SystemTimeToFileTime *syscall.Proc

// [SystemTimeToTzSpecificLocalTime] function.
//
// Example:
//
//	stUtc := win.GetSystemTime()
//	stLocal, _ := win.SystemTimeToTzSpecificLocalTime(nil, &stUtc)
//
// [SystemTimeToTzSpecificLocalTime]: https://learn.microsoft.com/en-us/windows/win32/api/timezoneapi/nf-timezoneapi-systemtimetotzspecificlocaltime
func SystemTimeToTzSpecificLocalTime(pTzInfo *TIME_ZONE_INFORMATION, pStUtc *SYSTEMTIME) (SYSTEMTIME, error) {
	var st SYSTEMTIME
	ret, _, err := syscall.SyscallN(
		dll.Kernel.Load(&_kernel_SystemTimeToTzSpecificLocalTime, "SystemTimeToTzSpecificLocalTime"),
		uintptr(unsafe.Pointer(pTzInfo)),
		uintptr(unsafe.Pointer(pStUtc)),
		uintptr(unsafe.Pointer(&st)))
	if ret == 0 {
		return SYSTEMTIME{}, co.ERROR(err)
	}
	return st, nil
}

var _kernel_SystemTimeToTzSpecificLocalTime *syscall.Proc

package main

import (
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// trackExplorerIcon snapshots the old Shell cache key before the linker
// replaces the file. The returned notification also refreshes open folder views.
func trackExplorerIcon(exe string) (func(), error) {
	path, err := filepath.Abs(exe)
	if err != nil {
		return nil, err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	dir, err := windows.UTF16PtrFromString(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil && err != windows.Errno(windows.S_FALSE) {
		return nil, err
	}
	defer windows.CoUninitialize()
	shell := windows.NewLazySystemDLL("shell32.dll")
	getInfo := shell.NewProc("SHGetFileInfoW")
	type fileInfo struct {
		icon        windows.Handle
		index       int32
		attributes  uint32
		displayName [260]uint16
		typeName    [80]uint16
	}
	var item fileInfo
	var location [windows.MAX_LONG_PATH]uint16
	var index int32
	var flags uint32
	const sysIconIndex = 0x4000
	ok, _, _ := getInfo.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&item)), unsafe.Sizeof(item), sysIconIndex)
	found := ok != 0 && explorerIconLocation(shell, name, location[:], &index, &flags)
	return func() {
		if found {
			shell.NewProc("SHUpdateImageW").Call(uintptr(unsafe.Pointer(&location[0])), uintptr(index), uintptr(flags), uintptr(item.index))
		}
		const updateItem, updateDir, pathW, flush = 0x2000, 0x1000, 0x5, 0x1000
		notify := shell.NewProc("SHChangeNotify")
		notify.Call(updateItem, pathW|flush, uintptr(unsafe.Pointer(name)), 0)
		notify.Call(updateDir, pathW|flush, uintptr(unsafe.Pointer(dir)), 0)
	}, nil
}

// For an EXE, IExtractIconW can return a per-file cache index and
// GIL_NOTFILENAME. The resource ordinal inside the PE is a different index.
func explorerIconLocation(shell *windows.LazyDLL, name *uint16, location []uint16, index *int32, flags *uint32) bool {
	itemIID, _ := windows.GUIDFromString("{43826d1e-e718-42ee-bc55-a1e261c37bfe}")
	uiHandler, _ := windows.GUIDFromString("{3981e225-f559-11d3-8e3a-00c04f6837d5}")
	extractIID, _ := windows.GUIDFromString("{000214fa-0000-0000-c000-000000000046}")
	type shellObject struct {
		vtable *[4]uintptr // IUnknown followed by BindToHandler or GetIconLocation
	}
	var item, extractor *shellObject
	hr, _, _ := shell.NewProc("SHCreateItemFromParsingName").Call(uintptr(unsafe.Pointer(name)), 0,
		uintptr(unsafe.Pointer(&itemIID)), uintptr(unsafe.Pointer(&item)))
	if int32(hr) < 0 || item == nil {
		return false
	}
	defer syscall.SyscallN(item.vtable[2], uintptr(unsafe.Pointer(item)))
	hr, _, _ = syscall.SyscallN(item.vtable[3], uintptr(unsafe.Pointer(item)), 0,
		uintptr(unsafe.Pointer(&uiHandler)), uintptr(unsafe.Pointer(&extractIID)), uintptr(unsafe.Pointer(&extractor)))
	if int32(hr) < 0 || extractor == nil {
		return false
	}
	defer syscall.SyscallN(extractor.vtable[2], uintptr(unsafe.Pointer(extractor)))
	hr, _, _ = syscall.SyscallN(extractor.vtable[3], uintptr(unsafe.Pointer(extractor)), 0,
		uintptr(unsafe.Pointer(&location[0])), uintptr(len(location)), uintptr(unsafe.Pointer(index)), uintptr(unsafe.Pointer(flags)))
	return hr == 0
}

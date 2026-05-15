//go:build windows

package main

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	gmemMoveable = 0x0002

	clipboardOpenRetries = 10
	clipboardRetryDelay  = 100 * time.Millisecond
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procOpenClipboard           = user32.NewProc("OpenClipboard")
	procCloseClipboard          = user32.NewProc("CloseClipboard")
	procEnumClipboardFormats    = user32.NewProc("EnumClipboardFormats")
	procGetClipboardData        = user32.NewProc("GetClipboardData")
	procSetClipboardData        = user32.NewProc("SetClipboardData")
	procEmptyClipboard          = user32.NewProc("EmptyClipboard")
	procRegisterClipboardFormat = user32.NewProc("RegisterClipboardFormatW")

	procGetConsoleWindow = kernel32.NewProc("GetConsoleWindow")
	procGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	procGlobalFree       = kernel32.NewProc("GlobalFree")
	procGlobalLock       = kernel32.NewProc("GlobalLock")
	procGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	procGlobalSize       = kernel32.NewProc("GlobalSize")
	procRtlMoveMemory    = kernel32.NewProc("RtlMoveMemory")
)

type clipboardImage struct {
	format uint32
	data   []byte
}

type pendingClipboardHandle struct {
	format uint32
	handle uintptr
}

func normalizeClipboard() (bool, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	pngFormat, ok := registerClipboardFormat("PNG")
	if !ok {
		return false, errReadImageData
	}

	if !openClipboardWithRetry(consoleWindow()) {
		return false, errOpenClipboard
	}
	defer closeClipboard()

	imageFormats := selectImageFormats(enumClipboardFormats(), pngFormat)
	if len(imageFormats) == 0 {
		return false, nil
	}

	images := make([]clipboardImage, 0, len(imageFormats))
	for _, format := range imageFormats {
		data, ok := readClipboardData(format)
		if !ok {
			return false, errReadImageData
		}
		images = append(images, clipboardImage{format: format, data: data})
	}

	handles, ok := allocateClipboardHandles(images)
	if !ok {
		return false, errWriteImageData
	}
	defer freePendingClipboardHandles(handles)

	if !emptyClipboard() {
		return false, errWriteImageData
	}

	for i := range handles {
		if !setClipboardData(handles[i].format, handles[i].handle) {
			freeGlobal(handles[i].handle)
			handles[i].handle = 0
			return false, errWriteImageData
		}
		handles[i].handle = 0
	}

	return true, nil
}

func registerClipboardFormat(name string) (uint32, bool) {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return 0, false
	}
	format, _, _ := procRegisterClipboardFormat.Call(uintptr(unsafe.Pointer(namePtr)))
	if format == 0 {
		return 0, false
	}
	return uint32(format), true
}

func consoleWindow() uintptr {
	hwnd, _, _ := procGetConsoleWindow.Call()
	return hwnd
}

func openClipboardWithRetry(owner uintptr) bool {
	for i := 0; i < clipboardOpenRetries; i++ {
		ok, _, _ := procOpenClipboard.Call(owner)
		if ok != 0 {
			return true
		}
		time.Sleep(clipboardRetryDelay)
	}
	return false
}

func closeClipboard() {
	procCloseClipboard.Call()
}

func enumClipboardFormats() []uint32 {
	var formats []uint32
	var current uintptr
	for {
		next, _, _ := procEnumClipboardFormats.Call(current)
		if next == 0 {
			return formats
		}
		formats = append(formats, uint32(next))
		current = next
	}
}

func readClipboardData(format uint32) ([]byte, bool) {
	handle, _, _ := procGetClipboardData.Call(uintptr(format))
	if handle == 0 {
		return nil, false
	}

	size, _, _ := procGlobalSize.Call(handle)
	if size == 0 {
		return nil, false
	}

	ptr, _, _ := procGlobalLock.Call(handle)
	if ptr == 0 {
		return nil, false
	}
	defer procGlobalUnlock.Call(handle)

	data := make([]byte, int(size))
	procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&data[0])), ptr, uintptr(len(data)))
	runtime.KeepAlive(data)
	return data, true
}

func allocateClipboardHandles(images []clipboardImage) ([]pendingClipboardHandle, bool) {
	handles := make([]pendingClipboardHandle, 0, len(images))
	for _, image := range images {
		handle, ok := allocateGlobal(image.data)
		if !ok {
			freePendingClipboardHandles(handles)
			return nil, false
		}
		handles = append(handles, pendingClipboardHandle{
			format: image.format,
			handle: handle,
		})
	}
	return handles, true
}

func allocateGlobal(data []byte) (uintptr, bool) {
	if len(data) == 0 {
		return 0, false
	}

	handle, _, _ := procGlobalAlloc.Call(gmemMoveable, uintptr(len(data)))
	if handle == 0 {
		return 0, false
	}

	ptr, _, _ := procGlobalLock.Call(handle)
	if ptr == 0 {
		freeGlobal(handle)
		return 0, false
	}

	procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	runtime.KeepAlive(data)
	procGlobalUnlock.Call(handle)
	return handle, true
}

func freePendingClipboardHandles(handles []pendingClipboardHandle) {
	for _, item := range handles {
		if item.handle != 0 {
			freeGlobal(item.handle)
		}
	}
}

func freeGlobal(handle uintptr) {
	procGlobalFree.Call(handle)
}

func emptyClipboard() bool {
	ok, _, _ := procEmptyClipboard.Call()
	return ok != 0
}

func setClipboardData(format uint32, handle uintptr) bool {
	result, _, _ := procSetClipboardData.Call(uintptr(format), handle)
	return result != 0
}

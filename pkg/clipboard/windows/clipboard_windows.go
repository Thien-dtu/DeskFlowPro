//go:build windows
// +build windows

package windows

import (
	"syscall"
	"time"
	"unsafe"
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	procOpenClipboard       = user32.NewProc("OpenClipboard")
	procCloseClipboard      = user32.NewProc("CloseClipboard")
	procEmptyClipboard      = user32.NewProc("EmptyClipboard")
	procGetClipboardData    = user32.NewProc("GetClipboardData")
	procSetClipboardData    = user32.NewProc("SetClipboardData")
	procGlobalLock          = kernel32.NewProc("GlobalLock")
	procGlobalUnlock        = kernel32.NewProc("GlobalUnlock")
	procGlobalAlloc         = kernel32.NewProc("GlobalAlloc")
	procGlobalSize          = kernel32.NewProc("GlobalSize")
)

const (
	CF_UNICODETEXT = 13
	GMEM_MOVEABLE  = 0x0002
)

// GetText retrieves text from the clipboard
func GetText() (string, error) {
	ret, _, _ := procOpenClipboard.Call(0)
	if ret == 0 {
		return "", syscall.GetLastError()
	}
	defer procCloseClipboard.Call()

	handle, _, _ := procGetClipboardData.Call(CF_UNICODETEXT)
	if handle == 0 {
		return "", nil
	}

	ptr, _, _ := procGlobalLock.Call(handle)
	if ptr == 0 {
		return "", syscall.GetLastError()
	}
	defer procGlobalUnlock.Call(handle)

	size, _, _ := procGlobalSize.Call(handle)
	if size == 0 {
		return "", nil
	}

	// Convert UTF-16 to string
	length := size / 2
	slice := (*[1 << 20]uint16)(unsafe.Pointer(ptr))[:length:length]

	// Find null terminator
	for i, v := range slice {
		if v == 0 {
			slice = slice[:i]
			break
		}
	}

	return syscall.UTF16ToString(slice), nil
}

// SetText sets text to the clipboard
func SetText(text string) error {
	ret, _, _ := procOpenClipboard.Call(0)
	if ret == 0 {
		return syscall.GetLastError()
	}
	defer procCloseClipboard.Call()

	procEmptyClipboard.Call()

	// Convert to UTF-16
	utf16, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}

	size := len(utf16) * 2

	handle, _, _ := procGlobalAlloc.Call(GMEM_MOVEABLE, uintptr(size))
	if handle == 0 {
		return syscall.GetLastError()
	}

	ptr, _, _ := procGlobalLock.Call(handle)
	if ptr == 0 {
		return syscall.GetLastError()
	}

	// Copy data
	dst := (*[1 << 20]uint16)(unsafe.Pointer(ptr))[:len(utf16):len(utf16)]
	copy(dst, utf16)

	procGlobalUnlock.Call(handle)

	ret, _, _ = procSetClipboardData.Call(CF_UNICODETEXT, handle)
	if ret == 0 {
		return syscall.GetLastError()
	}

	return nil
}

// Monitor monitors the clipboard for changes
type Monitor struct {
	lastText string
	callback func(string)
}

// NewMonitor creates a new clipboard monitor
func NewMonitor(callback func(string)) *Monitor {
	return &Monitor{
		callback: callback,
	}
}

// Start starts monitoring the clipboard
func (m *Monitor) Start() {
	go func() {
		for {
			text, err := GetText()
			if err == nil && text != m.lastText && text != "" {
				m.lastText = text
				if m.callback != nil {
					m.callback(text)
				}
			}
			// Poll every 200ms
			time.Sleep(200 * time.Millisecond)
		}
	}()
}

//go:build windows
// +build windows

package windows

import (
	"syscall"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procSendInput        = user32.NewProc("SendInput")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procSetCursorPos     = user32.NewProc("SetCursorPos")
	procGetSystemMetrics = user32.NewProc("GetSystemMetrics")
)

const (
	INPUT_MOUSE    = 0
	INPUT_KEYBOARD = 1

	MOUSEEVENTF_MOVE       = 0x0001
	MOUSEEVENTF_LEFTDOWN   = 0x0002
	MOUSEEVENTF_LEFTUP     = 0x0004
	MOUSEEVENTF_RIGHTDOWN  = 0x0008
	MOUSEEVENTF_RIGHTUP    = 0x0010
	MOUSEEVENTF_MIDDLEDOWN = 0x0020
	MOUSEEVENTF_MIDDLEUP   = 0x0040
	MOUSEEVENTF_WHEEL      = 0x0800
	MOUSEEVENTF_HWHEEL     = 0x1000
	MOUSEEVENTF_ABSOLUTE   = 0x8000

	KEYEVENTF_KEYDOWN       = 0x0000
	KEYEVENTF_EXTENDEDKEY   = 0x0001
	KEYEVENTF_KEYUP         = 0x0002
	KEYEVENTF_UNICODE       = 0x0004
	KEYEVENTF_SCANCODE      = 0x0008

	SM_CXSCREEN = 0
	SM_CYSCREEN = 1

	WHEEL_DELTA = 120
)

type POINT struct {
	X, Y int32
}

type MOUSEINPUT struct {
	Dx          int32
	Dy          int32
	MouseData   uint32
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type KEYBDINPUT struct {
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
	_           [8]byte // padding
}

type INPUT struct {
	Type uint32
	_    [4]byte // padding for alignment
	Mi   MOUSEINPUT
	_    [8]byte // ensure proper size
}

type KEYINPUT struct {
	Type uint32
	_    [4]byte
	Ki   KEYBDINPUT
}

// GetCursorPosition returns the current cursor position
func GetCursorPosition() (x, y int, err error) {
	var pt POINT
	ret, _, err := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if ret == 0 {
		return 0, 0, err
	}
	return int(pt.X), int(pt.Y), nil
}

// SetCursorPosition sets the cursor position
func SetCursorPosition(x, y int) error {
	ret, _, err := procSetCursorPos.Call(uintptr(x), uintptr(y))
	if ret == 0 {
		return err
	}
	return nil
}

// GetScreenSize returns the screen dimensions
func GetScreenSize() (width, height int) {
	w, _, _ := procGetSystemMetrics.Call(SM_CXSCREEN)
	h, _, _ := procGetSystemMetrics.Call(SM_CYSCREEN)
	return int(w), int(h)
}

// MoveMouse moves the mouse cursor
func MoveMouse(x, y int) error {
	return SetCursorPosition(x, y)
}

// SendMouseButton sends a mouse button event
func SendMouseButton(button int, down bool) error {
	var flags uint32

	switch button {
	case 1: // Left button
		if down {
			flags = MOUSEEVENTF_LEFTDOWN
		} else {
			flags = MOUSEEVENTF_LEFTUP
		}
	case 2: // Middle button
		if down {
			flags = MOUSEEVENTF_MIDDLEDOWN
		} else {
			flags = MOUSEEVENTF_MIDDLEUP
		}
	case 3: // Right button
		if down {
			flags = MOUSEEVENTF_RIGHTDOWN
		} else {
			flags = MOUSEEVENTF_RIGHTUP
		}
	}

	input := INPUT{
		Type: INPUT_MOUSE,
		Mi: MOUSEINPUT{
			DwFlags: flags,
		},
	}

	ret, _, err := procSendInput.Call(
		1,
		uintptr(unsafe.Pointer(&input)),
		unsafe.Sizeof(input),
	)

	if ret == 0 {
		return err
	}
	return nil
}

// SendMouseScroll sends a mouse scroll event
func SendMouseScroll(deltaX, deltaY int) error {
	if deltaY != 0 {
		input := INPUT{
			Type: INPUT_MOUSE,
			Mi: MOUSEINPUT{
				MouseData: uint32(deltaY * WHEEL_DELTA),
				DwFlags:   MOUSEEVENTF_WHEEL,
			},
		}

		ret, _, err := procSendInput.Call(
			1,
			uintptr(unsafe.Pointer(&input)),
			unsafe.Sizeof(input),
		)

		if ret == 0 {
			return err
		}
	}

	if deltaX != 0 {
		input := INPUT{
			Type: INPUT_MOUSE,
			Mi: MOUSEINPUT{
				MouseData: uint32(deltaX * WHEEL_DELTA),
				DwFlags:   MOUSEEVENTF_HWHEEL,
			},
		}

		ret, _, err := procSendInput.Call(
			1,
			uintptr(unsafe.Pointer(&input)),
			unsafe.Sizeof(input),
		)

		if ret == 0 {
			return err
		}
	}

	return nil
}

// SendKey sends a keyboard event
func SendKey(vkCode uint32, scanCode uint32, down bool) error {
	var flags uint32 = KEYEVENTF_SCANCODE

	if !down {
		flags |= KEYEVENTF_KEYUP
	}

	// Check if it's an extended key
	if vkCode >= 0x21 && vkCode <= 0x2E {
		flags |= KEYEVENTF_EXTENDEDKEY
	}

	input := KEYINPUT{
		Type: INPUT_KEYBOARD,
		Ki: KEYBDINPUT{
			WVk:     uint16(vkCode),
			WScan:   uint16(scanCode),
			DwFlags: flags,
		},
	}

	ret, _, err := procSendInput.Call(
		1,
		uintptr(unsafe.Pointer(&input)),
		unsafe.Sizeof(input),
	)

	if ret == 0 {
		return err
	}
	return nil
}

// IsAtScreenEdge checks if the cursor is at a screen edge
func IsAtScreenEdge(edge string, threshold int) bool {
	x, y, err := GetCursorPosition()
	if err != nil {
		return false
	}

	width, height := GetScreenSize()

	switch edge {
	case "left":
		return x <= threshold
	case "right":
		return x >= width-threshold
	case "top":
		return y <= threshold
	case "bottom":
		return y >= height-threshold
	}

	return false
}

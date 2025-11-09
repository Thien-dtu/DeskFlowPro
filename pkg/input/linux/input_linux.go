//go:build linux
// +build linux

package linux

/*
#cgo LDFLAGS: -lX11 -lXtst
#include <X11/Xlib.h>
#include <X11/extensions/XTest.h>
#include <stdlib.h>

Display* openDisplay() {
    return XOpenDisplay(NULL);
}

void closeDisplay(Display* display) {
    XCloseDisplay(display);
}

int getScreenWidth(Display* display) {
    return DisplayWidth(display, DefaultScreen(display));
}

int getScreenHeight(Display* display) {
    return DisplayHeight(display, DefaultScreen(display));
}

void getCursorPos(Display* display, int* x, int* y) {
    Window root, child;
    int root_x, root_y, win_x, win_y;
    unsigned int mask;

    root = DefaultRootWindow(display);
    XQueryPointer(display, root, &root, &child, &root_x, &root_y, &win_x, &win_y, &mask);

    *x = root_x;
    *y = root_y;
}

void setCursorPos(Display* display, int x, int y) {
    Window root = DefaultRootWindow(display);
    XWarpPointer(display, None, root, 0, 0, 0, 0, x, y);
    XFlush(display);
}

void sendMouseButton(Display* display, int button, int is_press) {
    XTestFakeButtonEvent(display, button, is_press, CurrentTime);
    XFlush(display);
}

void sendKey(Display* display, unsigned int keycode, int is_press) {
    XTestFakeKeyEvent(display, keycode, is_press, CurrentTime);
    XFlush(display);
}
*/
import "C"
import (
	"errors"
	"unsafe"
)

var display *C.Display

// Initialize opens the X11 display
func Initialize() error {
	display = C.openDisplay()
	if display == nil {
		return errors.New("failed to open X11 display")
	}
	return nil
}

// Cleanup closes the X11 display
func Cleanup() {
	if display != nil {
		C.closeDisplay(display)
		display = nil
	}
}

// GetCursorPosition returns the current cursor position
func GetCursorPosition() (x, y int, err error) {
	if display == nil {
		return 0, 0, errors.New("display not initialized")
	}

	var cx, cy C.int
	C.getCursorPos(display, &cx, &cy)
	return int(cx), int(cy), nil
}

// SetCursorPosition sets the cursor position
func SetCursorPosition(x, y int) error {
	if display == nil {
		return errors.New("display not initialized")
	}

	C.setCursorPos(display, C.int(x), C.int(y))
	return nil
}

// GetScreenSize returns the screen dimensions
func GetScreenSize() (width, height int) {
	if display == nil {
		return 0, 0
	}

	w := C.getScreenWidth(display)
	h := C.getScreenHeight(display)
	return int(w), int(h)
}

// MoveMouse moves the mouse cursor
func MoveMouse(x, y int) error {
	return SetCursorPosition(x, y)
}

// SendMouseButton sends a mouse button event
func SendMouseButton(button int, down bool) error {
	if display == nil {
		return errors.New("display not initialized")
	}

	var isPress C.int
	if down {
		isPress = 1
	} else {
		isPress = 0
	}

	C.sendMouseButton(display, C.int(button), isPress)
	return nil
}

// SendMouseScroll sends a mouse scroll event
func SendMouseScroll(deltaX, deltaY int) error {
	if display == nil {
		return errors.New("display not initialized")
	}

	// Scroll up/down
	if deltaY > 0 {
		// Scroll up (button 4)
		for i := 0; i < deltaY; i++ {
			C.sendMouseButton(display, 4, 1)
			C.sendMouseButton(display, 4, 0)
		}
	} else if deltaY < 0 {
		// Scroll down (button 5)
		for i := 0; i < -deltaY; i++ {
			C.sendMouseButton(display, 5, 1)
			C.sendMouseButton(display, 5, 0)
		}
	}

	// Horizontal scroll
	if deltaX > 0 {
		// Scroll right (button 6)
		for i := 0; i < deltaX; i++ {
			C.sendMouseButton(display, 6, 1)
			C.sendMouseButton(display, 6, 0)
		}
	} else if deltaX < 0 {
		// Scroll left (button 7)
		for i := 0; i < -deltaX; i++ {
			C.sendMouseButton(display, 7, 1)
			C.sendMouseButton(display, 7, 0)
		}
	}

	return nil
}

// SendKey sends a keyboard event
func SendKey(vkCode uint32, scanCode uint32, down bool) error {
	if display == nil {
		return errors.New("display not initialized")
	}

	var isPress C.int
	if down {
		isPress = 1
	} else {
		isPress = 0
	}

	// Use the scanCode for X11 keycode
	C.sendKey(display, C.uint(scanCode), isPress)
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

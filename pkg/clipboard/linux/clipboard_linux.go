//go:build linux
// +build linux

package linux

/*
#cgo LDFLAGS: -lX11
#include <X11/Xlib.h>
#include <X11/Xatom.h>
#include <stdlib.h>
#include <string.h>

Display* openClipboardDisplay() {
    return XOpenDisplay(NULL);
}

void closeClipboardDisplay(Display* display) {
    if (display) {
        XCloseDisplay(display);
    }
}

char* getClipboardText(Display* display) {
    Window window = DefaultRootWindow(display);
    Atom clipboard = XInternAtom(display, "CLIPBOARD", False);
    Atom utf8 = XInternAtom(display, "UTF8_STRING", False);
    Atom targets = XInternAtom(display, "TARGETS", False);
    Atom property = XInternAtom(display, "XSEL_DATA", False);

    Window owner = XGetSelectionOwner(display, clipboard);
    if (owner == None) {
        return NULL;
    }

    XConvertSelection(display, clipboard, utf8, property, window, CurrentTime);
    XFlush(display);

    XEvent event;
    int timeout = 100; // 100ms timeout
    while (timeout > 0) {
        if (XCheckTypedWindowEvent(display, window, SelectionNotify, &event)) {
            if (event.xselection.property == None) {
                return NULL;
            }

            Atom actual_type;
            int actual_format;
            unsigned long nitems, bytes_after;
            unsigned char* data = NULL;

            XGetWindowProperty(display, window, property, 0, ~0L, False,
                             AnyPropertyType, &actual_type, &actual_format,
                             &nitems, &bytes_after, &data);

            if (data) {
                char* result = strdup((char*)data);
                XFree(data);
                XDeleteProperty(display, window, property);
                return result;
            }
            return NULL;
        }
        usleep(1000); // 1ms
        timeout--;
    }

    return NULL;
}

void setClipboardText(Display* display, const char* text) {
    Window window = XCreateSimpleWindow(display, DefaultRootWindow(display),
                                       0, 0, 1, 1, 0, 0, 0);

    Atom clipboard = XInternAtom(display, "CLIPBOARD", False);
    Atom utf8 = XInternAtom(display, "UTF8_STRING", False);
    Atom targets = XInternAtom(display, "TARGETS", False);
    Atom property = XInternAtom(display, "XSEL_DATA", False);

    XSetSelectionOwner(display, clipboard, window, CurrentTime);

    if (XGetSelectionOwner(display, clipboard) != window) {
        XDestroyWindow(display, window);
        return;
    }

    // Store the text
    XChangeProperty(display, window, property, utf8, 8, PropModeReplace,
                   (unsigned char*)text, strlen(text));

    XFlush(display);

    // Keep the window alive to maintain clipboard ownership
    // In a real implementation, this should be handled by the main event loop
}
*/
import "C"
import (
	"errors"
	"time"
	"unsafe"
)

var clipboardDisplay *C.Display

// Initialize opens the X11 display for clipboard operations
func Initialize() error {
	clipboardDisplay = C.openClipboardDisplay()
	if clipboardDisplay == nil {
		return errors.New("failed to open X11 display for clipboard")
	}
	return nil
}

// Cleanup closes the clipboard display
func Cleanup() {
	if clipboardDisplay != nil {
		C.closeClipboardDisplay(clipboardDisplay)
		clipboardDisplay = nil
	}
}

// GetText retrieves text from the clipboard
func GetText() (string, error) {
	if clipboardDisplay == nil {
		return "", errors.New("clipboard display not initialized")
	}

	cText := C.getClipboardText(clipboardDisplay)
	if cText == nil {
		return "", nil
	}
	defer C.free(unsafe.Pointer(cText))

	return C.GoString(cText), nil
}

// SetText sets text to the clipboard
func SetText(text string) error {
	if clipboardDisplay == nil {
		return errors.New("clipboard display not initialized")
	}

	cText := C.CString(text)
	defer C.free(unsafe.Pointer(cText))

	C.setClipboardText(clipboardDisplay, cText)
	return nil
}

// Monitor monitors the clipboard for changes
type Monitor struct {
	lastText string
	callback func(string)
	done     chan bool
}

// NewMonitor creates a new clipboard monitor
func NewMonitor(callback func(string)) *Monitor {
	return &Monitor{
		callback: callback,
		done:     make(chan bool),
	}
}

// Start starts monitoring the clipboard
func (m *Monitor) Start() {
	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				text, err := GetText()
				if err == nil && text != m.lastText && text != "" {
					m.lastText = text
					if m.callback != nil {
						m.callback(text)
					}
				}
			case <-m.done:
				return
			}
		}
	}()
}

// Stop stops monitoring the clipboard
func (m *Monitor) Stop() {
	close(m.done)
}

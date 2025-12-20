//go:build linux

package keyboard

/*
#cgo LDFLAGS: -lX11 -lXtst

#include <X11/Xlib.h>
#include <X11/Xutil.h>
#include <X11/extensions/record.h>
#include <X11/XKBlib.h>
#include <stdlib.h>
#include <string.h>

// Forward declaration for Go callback
extern void goLinuxKeyEventCallback(int keycode, unsigned int state);

// Global state for XRecord
static Display *data_display = NULL;
static Display *ctrl_display = NULL;
static XRecordContext record_ctx = 0;
static int recording_active = 0;

// Callback from XRecord - called in the data connection thread
static void record_callback(XPointer closure, XRecordInterceptData *data) {
    if (data->category != XRecordFromServer) {
        XRecordFreeData(data);
        return;
    }

    // The data->data contains the event
    // For keyboard events, the first byte is the event type
    unsigned char *event_data = (unsigned char *)data->data;
    int event_type = event_data[0] & 0x7F;  // Mask off the send_event bit

    // KeyPress = 2 in X11 protocol
    if (event_type == KeyPress) {
        // Extract keycode from the event (offset 1 in the event structure)
        int keycode = event_data[1];

        // Extract state/modifiers (offset 28-29 in the event, little-endian)
        unsigned int state = event_data[28] | (event_data[29] << 8);

        goLinuxKeyEventCallback(keycode, state);
    }

    XRecordFreeData(data);
}

// Initialize XRecord - returns 0 on success, negative on error
static int initXRecord(void) {
    // Open two displays - one for control, one for data
    ctrl_display = XOpenDisplay(NULL);
    if (!ctrl_display) {
        return -1;  // Cannot open display
    }

    data_display = XOpenDisplay(NULL);
    if (!data_display) {
        XCloseDisplay(ctrl_display);
        ctrl_display = NULL;
        return -1;  // Cannot open display
    }

    // Check for XRecord extension
    int major, minor;
    if (!XRecordQueryVersion(ctrl_display, &major, &minor)) {
        XCloseDisplay(data_display);
        XCloseDisplay(ctrl_display);
        data_display = NULL;
        ctrl_display = NULL;
        return -2;  // XRecord not available
    }

    // Setup record range - capture keyboard events
    XRecordRange *range = XRecordAllocRange();
    if (!range) {
        XCloseDisplay(data_display);
        XCloseDisplay(ctrl_display);
        data_display = NULL;
        ctrl_display = NULL;
        return -3;  // Allocation failed
    }

    range->device_events.first = KeyPress;
    range->device_events.last = KeyPress;  // Only key press, not release

    // Create record context
    XRecordClientSpec clients = XRecordAllClients;
    record_ctx = XRecordCreateContext(ctrl_display, 0, &clients, 1, &range, 1);
    XFree(range);

    if (!record_ctx) {
        XCloseDisplay(data_display);
        XCloseDisplay(ctrl_display);
        data_display = NULL;
        ctrl_display = NULL;
        return -4;  // Context creation failed
    }

    XSync(ctrl_display, False);
    return 0;  // Success
}

// Start recording (blocking - run in goroutine)
static void startRecording(void) {
    recording_active = 1;
    // This call blocks until XRecordDisableContext is called
    XRecordEnableContext(data_display, record_ctx, record_callback, NULL);
    recording_active = 0;
}

// Stop recording
static void stopRecording(void) {
    if (recording_active && record_ctx && ctrl_display) {
        XRecordDisableContext(ctrl_display, record_ctx);
    }

    if (record_ctx && ctrl_display) {
        XRecordFreeContext(ctrl_display, record_ctx);
        record_ctx = 0;
    }

    if (ctrl_display) {
        XCloseDisplay(ctrl_display);
        ctrl_display = NULL;
    }

    if (data_display) {
        XCloseDisplay(data_display);
        data_display = NULL;
    }
}

// Convert keycode to character using the data display
static unsigned int keycodeToChar(int keycode, unsigned int state) {
    if (!data_display) return 0;

    // Use XkbKeycodeToKeysym for proper key translation
    // Group 0, level depends on shift state
    int level = (state & ShiftMask) ? 1 : 0;
    KeySym keysym = XkbKeycodeToKeysym(data_display, keycode, 0, level);

    // Check if it's a printable ASCII character
    if (keysym >= 0x20 && keysym <= 0x7E) {
        return (unsigned int)keysym;
    }

    // For non-ASCII, try XLookupString with a fake event
    XKeyEvent fake_event;
    memset(&fake_event, 0, sizeof(fake_event));
    fake_event.display = data_display;
    fake_event.keycode = keycode;
    fake_event.state = state;
    fake_event.type = KeyPress;

    char buffer[8];
    KeySym ks;
    int len = XLookupString(&fake_event, buffer, sizeof(buffer) - 1, &ks, NULL);

    if (len > 0) {
        // Return the first byte (simplified - proper UTF-8 handling would be more complex)
        return (unsigned char)buffer[0];
    }

    // Return the keysym for non-printable keys (like backspace)
    // This allows the application to handle special keys
    if (keysym == XK_BackSpace) {
        return 0x08;  // Backspace
    }

    return 0;
}

// Get keysym for a keycode (for special key detection)
static unsigned long getKeysym(int keycode, unsigned int state) {
    if (!data_display) return 0;
    int level = (state & ShiftMask) ? 1 : 0;
    return XkbKeycodeToKeysym(data_display, keycode, 0, level);
}
*/
import "C"

import (
	"errors"
	"os"
	"sync"
	"time"
	"unsafe"
)

// linuxHook implements the Hook interface for Linux using X11 XRecord
type linuxHook struct {
	events  chan KeyEvent
	stop    chan struct{}
	stopped bool
	started bool
	mu      sync.Mutex
}

// Global reference for C callback to access
var (
	globalLinuxHook *linuxHook
	linuxHookMutex  sync.Mutex
)

func newPlatformHook() (Hook, error) {
	return &linuxHook{
		events: make(chan KeyEvent, 100),
		stop:   make(chan struct{}),
	}, nil
}

// Start begins capturing keyboard events
func (h *linuxHook) Start() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.started {
		return nil // Already started
	}

	// Check for Wayland-only session
	if os.Getenv("XDG_SESSION_TYPE") == "wayland" && os.Getenv("DISPLAY") == "" {
		return errors.New("Wayland-only sessions not supported - WTFKey requires X11 or XWayland. Please run with DISPLAY set or use an X11 session")
	}

	// Set global reference before initializing
	linuxHookMutex.Lock()
	globalLinuxHook = h
	linuxHookMutex.Unlock()

	// Initialize XRecord
	result := C.initXRecord()
	if result != 0 {
		linuxHookMutex.Lock()
		globalLinuxHook = nil
		linuxHookMutex.Unlock()

		switch result {
		case -1:
			return errors.New("cannot open X display - is DISPLAY environment variable set?")
		case -2:
			return errors.New("XRecord extension not available - please ensure libXtst is installed")
		case -3:
			return errors.New("failed to allocate XRecord range")
		case -4:
			return errors.New("failed to create XRecord context")
		default:
			return errors.New("XRecord initialization failed")
		}
	}

	h.started = true

	// Start recording in separate goroutine (blocking call)
	go func() {
		C.startRecording()
	}()

	// Monitor for stop signal
	go func() {
		<-h.stop
		C.stopRecording()
	}()

	return nil
}

// Stop stops capturing keyboard events
func (h *linuxHook) Stop() {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.stopped {
		return
	}
	h.stopped = true

	// Signal stop - this triggers stopRecording via the goroutine
	close(h.stop)

	// Clear global reference
	linuxHookMutex.Lock()
	globalLinuxHook = nil
	linuxHookMutex.Unlock()

	close(h.events)
}

// Events returns channel of key events
func (h *linuxHook) Events() <-chan KeyEvent {
	return h.events
}

//export goLinuxKeyEventCallback
func goLinuxKeyEventCallback(keycode C.int, state C.uint) {
	linuxHookMutex.Lock()
	h := globalLinuxHook
	linuxHookMutex.Unlock()

	if h == nil {
		return
	}

	// Convert keycode to character
	char := rune(C.keycodeToChar(keycode, state))

	// Get keysym for special key detection
	keysym := C.getKeysym(keycode, state)

	// Map X11 modifier state to our Modifiers struct
	// X11 modifier masks
	const (
		ShiftMask   = 1 << 0
		LockMask    = 1 << 1 // Caps Lock
		ControlMask = 1 << 2
		Mod1Mask    = 1 << 3 // Alt
		Mod2Mask    = 1 << 4 // Num Lock
		Mod3Mask    = 1 << 5
		Mod4Mask    = 1 << 6 // Super/Meta/Windows
		Mod5Mask    = 1 << 7
	)

	mods := Modifiers{
		Shift: (uint(state) & ShiftMask) != 0,
		Ctrl:  (uint(state) & ControlMask) != 0,
		Alt:   (uint(state) & Mod1Mask) != 0,
		Meta:  (uint(state) & Mod4Mask) != 0,
	}

	// Use keysym as keycode for consistency with special key handling
	// XK_BackSpace = 0xff08
	keyCodeValue := uint16(keycode)
	if keysym == 0xff08 { // XK_BackSpace
		keyCodeValue = 0x08 // Use VK_BACK for compatibility
	}

	event := KeyEvent{
		Char:      char,
		KeyCode:   keyCodeValue,
		Modifiers: mods,
		Timestamp: time.Now(),
	}

	// Non-blocking send
	select {
	case h.events <- event:
	default:
		// Channel full, drop event
	}
}

// Ensure goLinuxKeyEventCallback is not optimized away
var _ = unsafe.Pointer(nil)

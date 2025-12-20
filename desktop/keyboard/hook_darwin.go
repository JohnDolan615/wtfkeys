//go:build darwin

package keyboard

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation -framework Carbon -framework ApplicationServices

#include <CoreGraphics/CoreGraphics.h>
#include <Carbon/Carbon.h>
#include <ApplicationServices/ApplicationServices.h>

// Forward declaration for Go callback
extern void goKeyEventCallback(CGEventType type, int64_t keycode, uint64_t flags, UniChar character);

// C callback that bridges to Go
static CGEventRef eventCallback(CGEventTapProxy proxy, CGEventType type, CGEventRef event, void *refcon) {
    // Handle tap disabled events (system may disable tap if it slows down events)
    if (type == kCGEventTapDisabledByTimeout || type == kCGEventTapDisabledByUserInput) {
        // Re-enable the tap
        CGEventTapEnable((CFMachPortRef)refcon, true);
        return event;
    }

    if (type == kCGEventKeyDown) {
        // Get keycode
        CGKeyCode keycode = (CGKeyCode)CGEventGetIntegerValueField(event, kCGKeyboardEventKeycode);

        // Get modifier flags
        CGEventFlags flags = CGEventGetFlags(event);

        // Get the character
        UniChar chars[4];
        UniCharCount actualLength = 0;
        CGEventKeyboardGetUnicodeString(event, 4, &actualLength, chars);

        UniChar character = 0;
        if (actualLength > 0) {
            character = chars[0];
        }

        goKeyEventCallback(type, (int64_t)keycode, (uint64_t)flags, character);
    }

    return event;
}

// Check accessibility permissions
static bool checkAccessibilityPermissions(void) {
    return AXIsProcessTrusted();
}

// Prompt for accessibility permissions
static void promptForAccessibility(void) {
    NSDictionary *options = @{(__bridge id)kAXTrustedCheckOptionPrompt: @YES};
    AXIsProcessTrustedWithOptions((__bridge CFDictionaryRef)options);
}

// Create event tap - returns NULL on failure
static CFMachPortRef createEventTap(void) {
    CGEventMask eventMask = (1 << kCGEventKeyDown);

    CFMachPortRef eventTap = CGEventTapCreate(
        kCGSessionEventTap,
        kCGHeadInsertEventTap,
        kCGEventTapOptionListenOnly,
        eventMask,
        eventCallback,
        NULL
    );

    return eventTap;
}

// Check if a CFMachPortRef is NULL
static bool isEventTapNull(CFMachPortRef ref) {
    return ref == NULL;
}

// Check if a CFRunLoopSourceRef is NULL
static bool isRunLoopSourceNull(CFRunLoopSourceRef ref) {
    return ref == NULL;
}

// Check if a CFRunLoopRef is NULL
static bool isRunLoopNull(CFRunLoopRef ref) {
    return ref == NULL;
}

// Enable/disable event tap (wrapper for bool type)
static void enableEventTap(CFMachPortRef tap, int enable) {
    CGEventTapEnable(tap, enable ? true : false);
}
*/
import "C"

import (
	"errors"
	"sync"
	"time"
	"unsafe"
)

// darwinHook implements the Hook interface for macOS using CGEventTap
type darwinHook struct {
	eventTap   C.CFMachPortRef
	runLoopSrc C.CFRunLoopSourceRef
	runLoop    C.CFRunLoopRef
	events     chan KeyEvent
	stop       chan struct{}
	stopped    bool
	started    bool
	mu         sync.Mutex
}

// Global reference for C callback to access
var (
	globalDarwinHook *darwinHook
	darwinHookMutex  sync.Mutex
)

func newPlatformHook() (Hook, error) {
	return &darwinHook{
		events: make(chan KeyEvent, 100),
		stop:   make(chan struct{}),
	}, nil
}

// Start begins capturing keyboard events
func (h *darwinHook) Start() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.started {
		return nil // Already started
	}

	// Check accessibility permissions
	if !bool(C.checkAccessibilityPermissions()) {
		C.promptForAccessibility()
		return errors.New("accessibility permission required: grant access in System Settings > Privacy & Security > Accessibility, then restart the application")
	}

	// Set global reference before creating tap (C callback needs it)
	darwinHookMutex.Lock()
	globalDarwinHook = h
	darwinHookMutex.Unlock()

	// Create event tap
	h.eventTap = C.createEventTap()
	if bool(C.isEventTapNull(h.eventTap)) {
		darwinHookMutex.Lock()
		globalDarwinHook = nil
		darwinHookMutex.Unlock()
		return errors.New("failed to create event tap - accessibility permissions may not be granted")
	}

	// Create run loop source
	h.runLoopSrc = C.CFMachPortCreateRunLoopSource(C.kCFAllocatorDefault, h.eventTap, 0)
	if bool(C.isRunLoopSourceNull(h.runLoopSrc)) {
		C.CFRelease(C.CFTypeRef(h.eventTap))
		h.eventTap = C.CFMachPortRef(C.NULL)
		darwinHookMutex.Lock()
		globalDarwinHook = nil
		darwinHookMutex.Unlock()
		return errors.New("failed to create run loop source")
	}

	h.started = true

	// Start run loop in goroutine
	go h.runEventLoop()

	return nil
}

// runEventLoop runs the CFRunLoop to receive events
func (h *darwinHook) runEventLoop() {
	// Get current run loop (this goroutine's)
	h.runLoop = C.CFRunLoopGetCurrent()

	// Add source to run loop
	C.CFRunLoopAddSource(h.runLoop, h.runLoopSrc, C.kCFRunLoopCommonModes)

	// Enable the tap
	C.enableEventTap(h.eventTap, 1)

	// Run the loop (blocks until stopped)
	C.CFRunLoopRun()
}

// Stop stops capturing keyboard events
func (h *darwinHook) Stop() {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.stopped {
		return
	}
	h.stopped = true

	// Signal stop
	close(h.stop)

	// Stop run loop
	if !bool(C.isRunLoopNull(h.runLoop)) {
		C.CFRunLoopStop(h.runLoop)
	}

	// Disable and release event tap
	if !bool(C.isEventTapNull(h.eventTap)) {
		C.enableEventTap(h.eventTap, 0)
		C.CFRelease(C.CFTypeRef(h.eventTap))
		h.eventTap = C.CFMachPortRef(C.NULL)
	}

	// Release run loop source
	if !bool(C.isRunLoopSourceNull(h.runLoopSrc)) {
		C.CFRelease(C.CFTypeRef(h.runLoopSrc))
		h.runLoopSrc = C.CFRunLoopSourceRef(C.NULL)
	}

	// Clear global reference
	darwinHookMutex.Lock()
	globalDarwinHook = nil
	darwinHookMutex.Unlock()

	close(h.events)
}

// Events returns channel of key events
func (h *darwinHook) Events() <-chan KeyEvent {
	return h.events
}

//export goKeyEventCallback
func goKeyEventCallback(eventType C.CGEventType, keycode C.int64_t, flags C.uint64_t, character C.UniChar) {
	darwinHookMutex.Lock()
	h := globalDarwinHook
	darwinHookMutex.Unlock()

	if h == nil {
		return
	}

	// Map modifier flags
	// CGEventFlags constants
	const (
		kCGEventFlagMaskShift     = 0x00020000
		kCGEventFlagMaskControl   = 0x00040000
		kCGEventFlagMaskAlternate = 0x00080000
		kCGEventFlagMaskCommand   = 0x00100000
	)

	mods := Modifiers{
		Shift: (uint64(flags) & kCGEventFlagMaskShift) != 0,
		Ctrl:  (uint64(flags) & kCGEventFlagMaskControl) != 0,
		Alt:   (uint64(flags) & kCGEventFlagMaskAlternate) != 0,
		Meta:  (uint64(flags) & kCGEventFlagMaskCommand) != 0,
	}

	event := KeyEvent{
		Char:      rune(character),
		KeyCode:   uint16(keycode),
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

// Ensure goKeyEventCallback is not optimized away
var _ = unsafe.Pointer(nil)

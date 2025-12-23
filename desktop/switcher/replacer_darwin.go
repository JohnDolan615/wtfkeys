//go:build darwin

package switcher

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation

#include <CoreGraphics/CoreGraphics.h>

void sendKeyEvent(CGKeyCode keyCode, bool keyDown) {
    CGEventRef event = CGEventCreateKeyboardEvent(NULL, keyCode, keyDown);
    CGEventPost(kCGHIDEventTap, event);
    CFRelease(event);
}

void sendUnicodeChar(UniChar character) {
    CGEventRef keyDown = CGEventCreateKeyboardEvent(NULL, 0, true);
    CGEventRef keyUp = CGEventCreateKeyboardEvent(NULL, 0, false);

    UniChar chars[1] = {character};
    CGEventKeyboardSetUnicodeString(keyDown, 1, chars);
    CGEventKeyboardSetUnicodeString(keyUp, 1, chars);

    CGEventPost(kCGHIDEventTap, keyDown);
    CGEventPost(kCGHIDEventTap, keyUp);

    CFRelease(keyDown);
    CFRelease(keyUp);
}
*/
import "C"

import (
	"time"
)

const (
	kVK_Delete = 0x33 // macOS backspace key code
)

type darwinReplacer struct{}

func newPlatformReplacer() (Replacer, error) {
	return &darwinReplacer{}, nil
}

func (r *darwinReplacer) Replace(oldLen int, newText string) error {
	// 1. Send backspaces to delete old text
	for i := 0; i < oldLen; i++ {
		C.sendKeyEvent(C.CGKeyCode(kVK_Delete), C.bool(true))
		C.sendKeyEvent(C.CGKeyCode(kVK_Delete), C.bool(false))
		time.Sleep(5 * time.Millisecond) // Small delay for stability
	}

	// 2. Send new text as Unicode characters
	for _, char := range newText {
		C.sendUnicodeChar(C.UniChar(char))
		time.Sleep(5 * time.Millisecond)
	}

	return nil
}

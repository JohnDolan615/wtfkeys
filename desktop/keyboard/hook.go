package keyboard

import "time"

// KeyEvent represents a keyboard input event
type KeyEvent struct {
	Char      rune      // The character typed
	KeyCode   uint16    // Raw keycode
	Modifiers Modifiers // Shift, Ctrl, Alt, etc.
	Timestamp time.Time
}

// Modifiers for key events
type Modifiers struct {
	Shift bool
	Ctrl  bool
	Alt   bool
	Meta  bool // Windows key / Command key
}

// Hook is the interface for platform-specific keyboard hooks
type Hook interface {
	// Start begins capturing keyboard events
	Start() error

	// Stop stops capturing keyboard events
	Stop()

	// Events returns channel of key events
	Events() <-chan KeyEvent
}

// NewHook creates platform-specific keyboard hook
// Implementation in hook_windows.go, hook_darwin.go, hook_linux.go
func NewHook() (Hook, error) {
	return newPlatformHook()
}

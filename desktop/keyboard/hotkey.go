package keyboard

import "strings"

// Hotkey modifier constants
const (
	MOD_ALT     = 0x0001
	MOD_CONTROL = 0x0002
	MOD_SHIFT   = 0x0004
	MOD_WIN     = 0x0008
)

// HotkeyHandler manages global hotkey registration and handling
type HotkeyHandler interface {
	// Register registers the global hotkey with the system
	Register() error

	// Unregister removes the global hotkey registration
	Unregister()

	// Wait returns a channel that signals when the hotkey is pressed
	Wait() <-chan struct{}
}

// NewHotkeyHandler creates a platform-specific hotkey handler
func NewHotkeyHandler(hotkey string, callback func()) (HotkeyHandler, error) {
	return newPlatformHotkeyHandler(hotkey, callback)
}

// ParseHotkey parses a hotkey string like "Ctrl+Shift+S" into modifiers and virtual key
func ParseHotkey(s string) (modifiers uint, vk uint) {
	parts := strings.Split(s, "+")
	for _, p := range parts {
		switch strings.ToLower(strings.TrimSpace(p)) {
		case "ctrl", "control":
			modifiers |= MOD_CONTROL
		case "shift":
			modifiers |= MOD_SHIFT
		case "alt":
			modifiers |= MOD_ALT
		case "win", "meta", "cmd", "super":
			modifiers |= MOD_WIN
		default:
			p = strings.TrimSpace(p)
			if len(p) == 1 {
				vk = uint(strings.ToUpper(p)[0])
			}
		}
	}
	return
}

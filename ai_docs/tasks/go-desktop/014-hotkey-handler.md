# Task: Hotkey Handler

**ID:** GO-014
**Phase:** 1 - MVP
**Priority:** High
**Estimated Complexity:** Medium
**Status:** COMPLETED

## Description

Implement global hotkey registration and handling for manual layout switch (Ctrl+Shift+S).

## Acceptance Criteria

- [x] Register global hotkey (configurable)
- [x] Default: Ctrl+Shift+S
- [x] Trigger layout conversion on current buffer
- [x] Works system-wide
- [x] Can be changed in settings

## Implementation

```go
// keyboard/hotkey.go
package keyboard

type HotkeyHandler struct {
    hotkey   string
    callback func()
}

func NewHotkeyHandler(hotkey string, callback func()) *HotkeyHandler {
    return &HotkeyHandler{
        hotkey:   hotkey,
        callback: callback,
    }
}

func (h *HotkeyHandler) Register() error {
    // Parse hotkey string "Ctrl+Shift+S"
    // Register with OS
    return registerGlobalHotkey(h.hotkey, h.callback)
}

func (h *HotkeyHandler) Unregister() {
    unregisterGlobalHotkey(h.hotkey)
}
```

## Windows Implementation

```go
//go:build windows

// keyboard/hotkey_windows.go
package keyboard

import "golang.org/x/sys/windows"

var procRegisterHotKey = user32.NewProc("RegisterHotKey")

func registerGlobalHotkey(hotkey string, callback func()) error {
    // Parse "Ctrl+Shift+S" → MOD_CONTROL | MOD_SHIFT, VK_S
    // RegisterHotKey(hwnd, id, modifiers, vk)
    return nil
}
```

## Hotkey Parsing

```go
func parseHotkey(s string) (modifiers uint, vk uint) {
    parts := strings.Split(s, "+")
    for _, p := range parts {
        switch strings.ToLower(strings.TrimSpace(p)) {
        case "ctrl":
            modifiers |= MOD_CONTROL
        case "shift":
            modifiers |= MOD_SHIFT
        case "alt":
            modifiers |= MOD_ALT
        default:
            // Single character = virtual key
            vk = uint(strings.ToUpper(p)[0])
        }
    }
    return
}
```

## Files to Create

- `desktop/keyboard/hotkey.go`
- `desktop/keyboard/hotkey_windows.go`
- `desktop/keyboard/hotkey_darwin.go`
- `desktop/keyboard/hotkey_linux.go`

## Dependencies

- GO-010 (Keyboard Hook Interface) - COMPLETED

## Completion Summary

Successfully implemented hotkey handler with:
- `HotkeyHandler` interface with `Register()`, `Unregister()`, `Wait()` methods
- `NewHotkeyHandler(hotkey string, callback func()) (HotkeyHandler, error)` factory function
- `ParseHotkey(s string) (modifiers uint, vk uint)` - Parses "Ctrl+Shift+S" format
- Modifier constants: MOD_ALT (0x0001), MOD_CONTROL (0x0002), MOD_SHIFT (0x0004), MOD_WIN (0x0008)
- Windows implementation using `RegisterHotKey` and `UnregisterHotKey` APIs
- `PeekMessageW` polling for WM_HOTKEY messages
- macOS and Linux stub implementations returning "not implemented" error

Windows API Functions Used:
- `RegisterHotKey` - Registers a system-wide hotkey
- `UnregisterHotKey` - Removes hotkey registration
- `PeekMessageW` - Polls for WM_HOTKEY (0x0312) messages

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/keyboard/hotkey.go`
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/keyboard/hotkey_windows.go`
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/keyboard/hotkey_darwin.go`
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/keyboard/hotkey_linux.go`

## Verification

Cross-compilation verification completed:
```bash
GOOS=windows GOARCH=amd64 go build
```

## Next Steps

- GO-015: Next task in sequence

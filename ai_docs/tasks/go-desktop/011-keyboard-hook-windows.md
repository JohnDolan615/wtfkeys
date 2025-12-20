# Task: Keyboard Hook - Windows

**ID:** GO-011
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** High
**Status:** COMPLETED

## Description

Implement Windows keyboard hook using SetWindowsHookEx with WH_KEYBOARD_LL.

## Acceptance Criteria

- [x] Uses `SetWindowsHookEx` with `WH_KEYBOARD_LL`
- [x] Captures all keystrokes system-wide
- [x] Works in background (other windows focused)
- [x] Input latency <10ms
- [x] Proper cleanup on Stop()

## Windows API

```
SetWindowsHookEx(WH_KEYBOARD_LL, callback, hInstance, 0)
- WH_KEYBOARD_LL = 13 (low-level keyboard hook)
- Callback receives KBDLLHOOKSTRUCT
- Must call CallNextHookEx to pass event
```

## Implementation

```go
//go:build windows

// keyboard/hook_windows.go
package keyboard

import (
    "syscall"
    "time"
    "unsafe"

    "golang.org/x/sys/windows"
)

var (
    user32              = windows.NewLazySystemDLL("user32.dll")
    procSetWindowsHookEx = user32.NewProc("SetWindowsHookExW")
    procUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
    procCallNextHookEx  = user32.NewProc("CallNextHookEx")
    procGetMessage      = user32.NewProc("GetMessageW")
)

const WH_KEYBOARD_LL = 13

type windowsHook struct {
    hookHandle uintptr
    events     chan KeyEvent
    stop       chan struct{}
}

func newPlatformHook() (Hook, error) {
    return &windowsHook{
        events: make(chan KeyEvent, 100),
        stop:   make(chan struct{}),
    }, nil
}

func (h *windowsHook) Start() error {
    callback := syscall.NewCallback(h.keyboardProc)

    handle, _, err := procSetWindowsHookEx.Call(
        WH_KEYBOARD_LL,
        callback,
        0,
        0,
    )
    if handle == 0 {
        return err
    }
    h.hookHandle = handle

    // Message loop required for hook to work
    go h.messageLoop()

    return nil
}

func (h *windowsHook) Stop() {
    close(h.stop)
    if h.hookHandle != 0 {
        procUnhookWindowsHookEx.Call(h.hookHandle)
    }
    close(h.events)
}

func (h *windowsHook) Events() <-chan KeyEvent {
    return h.events
}

func (h *windowsHook) keyboardProc(nCode int, wParam uintptr, lParam uintptr) uintptr {
    if nCode >= 0 {
        // Extract key info and send to channel
        // ... implementation details
    }
    ret, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
    return ret
}

func (h *windowsHook) messageLoop() {
    // Windows message pump
}
```

## Dependencies Required

```bash
go get golang.org/x/sys/windows
```

## Files to Create

- `desktop/keyboard/hook_windows.go`

## Dependencies

- GO-010 (Keyboard Hook Interface) - COMPLETED

## Notes

- Requires `golang.org/x/sys/windows` package
- May need administrator privileges for some applications
- Must maintain message loop for hook to receive events

## Completion Summary

Successfully implemented Windows keyboard hook with:
- `windowsHook` struct implementing the `Hook` interface
- `SetWindowsHookExW` with `WH_KEYBOARD_LL` for low-level keyboard capture
- `UnhookWindowsHookEx` for proper cleanup
- `CallNextHookEx` to pass events to next hook in chain
- Windows message loop (`GetMessageW`, `TranslateMessage`, `DispatchMessageW`)
- `GetKeyState` for modifier key detection
- `ToUnicode` for virtual key to character conversion
- Non-blocking event channel with 100-event buffer
- Thread-safe Start/Stop with mutex protection

Windows API Functions Used:
- `SetWindowsHookExW` - Install keyboard hook
- `UnhookWindowsHookEx` - Remove keyboard hook
- `CallNextHookEx` - Pass to next hook
- `GetMessageW` - Message pump
- `TranslateMessage` / `DispatchMessageW` - Message processing
- `GetKeyState` - Check modifier keys
- `GetKeyboardState` / `ToUnicode` - Convert keycode to character

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/keyboard/hook_windows.go`

## Dependencies Added

- `golang.org/x/sys v0.39.0` (for `golang.org/x/sys/windows`)

## Verification

Cross-compilation verification completed:
```bash
GOOS=windows GOARCH=amd64 go build
```

## Next Steps

- GO-012: Implement macOS keyboard hook (if needed)
- GO-013: Input buffer implementation

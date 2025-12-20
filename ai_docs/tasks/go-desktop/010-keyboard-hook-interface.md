# Task: Keyboard Hook Interface

**ID:** GO-010
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** Low
**Status:** COMPLETED

## Description

Define the keyboard hook interface that platform-specific implementations will follow.

## Acceptance Criteria

- [x] Define `Hook` interface in `keyboard/hook.go`
- [x] Define `KeyEvent` struct
- [x] Interface methods: `Start()`, `Stop()`, `Events()`
- [x] Events channel for async key delivery

## Implementation

```go
// keyboard/hook.go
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
```

## Files to Create

- `desktop/keyboard/hook.go`

## Dependencies

- GO-001 (Project Setup) - COMPLETED

## Notes

The interface is OS-agnostic. Platform-specific implementations will be in separate files with build tags.

## Completion Summary

Successfully defined keyboard hook interface with:
- `KeyEvent` struct with Char, KeyCode, Modifiers, Timestamp fields
- `Modifiers` struct with Shift, Ctrl, Alt, Meta flags
- `Hook` interface with Start(), Stop(), Events() methods
- `NewHook()` factory function that delegates to platform-specific `newPlatformHook()`

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/keyboard/hook.go`

## Verification

Cross-compilation verification completed:
```bash
GOOS=windows GOARCH=amd64 go build ./keyboard/...
```

## Next Steps

- GO-011: Implement Windows keyboard hook

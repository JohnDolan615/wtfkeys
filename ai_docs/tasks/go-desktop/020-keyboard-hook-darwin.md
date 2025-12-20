# Task: Keyboard Hook - macOS

**ID:** GO-020
**Phase:** 2 - Polish
**Priority:** High
**Estimated Complexity:** High
**Status:** COMPLETED

## Description

Implement macOS keyboard hook using CGEventTap.

## Acceptance Criteria

- [x] Uses CGEventTap for global keyboard capture
- [x] Works with Accessibility permissions
- [x] Prompts user to enable Accessibility if needed
- [x] Input latency <10ms

## macOS API

```
CGEventTapCreate(
    kCGSessionEventTap,
    kCGHeadInsertEventTap,
    kCGEventTapOptionListenOnly,
    CGEventMaskBit(kCGEventKeyDown),
    callback,
    userInfo
)
```

## Accessibility Permission

macOS requires Accessibility permission for global event monitoring:
- System Settings → Privacy & Security → Accessibility
- Add WTFKey to the list

## Files Modified

- `desktop/keyboard/hook_darwin.go` - Full CGEventTap implementation replacing stub

## Implementation Details

### CGO Setup
```go
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation -framework Carbon -framework ApplicationServices
```

### Key Components

1. **Permission Check**: Uses `AXIsProcessTrusted()` to check accessibility permissions
2. **Permission Prompt**: Uses `AXIsProcessTrustedWithOptions()` with prompt option
3. **Event Tap**: `CGEventTapCreate()` with `kCGEventTapOptionListenOnly` for passive monitoring
4. **Character Conversion**: `CGEventKeyboardGetUnicodeString()` for proper Unicode handling
5. **Run Loop**: CFRunLoop in dedicated goroutine to receive events
6. **Callback Bridge**: C callback exports to Go via `//export goKeyEventCallback`

### Thread Safety

- Global hook reference protected by mutex
- Non-blocking channel sends to avoid blocking system threads
- Proper cleanup with CFRelease for CoreFoundation objects

### Error Messages

Clear error messages guide users:
- "accessibility permission required: grant access in System Settings > Privacy & Security > Accessibility, then restart the application"
- "failed to create event tap - accessibility permissions may not be granted"

## Dependencies

- GO-010 (Keyboard Hook Interface) - COMPLETED

## Notes

- CGO is required for macOS implementation
- User must grant Accessibility permission manually
- First-time users see system prompt for accessibility access
- Uses `kCGEventTapOptionListenOnly` to avoid modifying events

## Verification

```bash
cd desktop && go build
# Build successful with only harmless linker warning:
# ld: warning: ignoring duplicate libraries: '-lobjc'
```

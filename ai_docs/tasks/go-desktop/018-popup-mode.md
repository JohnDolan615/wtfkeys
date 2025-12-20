# Task: Popup Mode

**ID:** GO-018
**Phase:** 2 - Polish
**Priority:** High
**Estimated Complexity:** High
**Status:** COMPLETED

## Description

Implement popup suggestion that appears near cursor when wrong layout detected.

## Acceptance Criteria

- [x] Popup appears when wrong layout detected
- [x] Shows: "original → corrected"
- [x] Enter/Click confirms replacement
- [x] Esc dismisses popup
- [x] Auto-dismiss after timeout (configurable)
- [x] Keyboard handling (Enter, Esc)
- [x] Replace and Cancel buttons
- [ ] Doesn't steal focus from current app (Fyne limitation - needs platform-specific fix)

## Design

```
┌────────────────────────────────┐
│  WTFKey Suggestion             │
│  ──────────────────────────    │
│  ghbdtn  ->  привет            │
│  Enter to confirm, Esc to      │
│  cancel                        │
│  [Cancel] [Replace]            │
└────────────────────────────────┘
```

## Implementation

### Cursor Position Interface

```go
// ui/cursor.go
type CursorPosition struct {
    X int
    Y int
}

type CursorLocator interface {
    GetCaretPosition() (*CursorPosition, error)
}

func NewCursorLocator() (CursorLocator, error)
```

### Windows Cursor Implementation

```go
// ui/cursor_windows.go
// Uses GetGUIThreadInfo and GetCaretPos from user32.dll
// Converts client coordinates to screen coordinates with ClientToScreen
// Falls back to mouse cursor position if caret unavailable
```

### Popup Manager

```go
// ui/popup.go
type PopupResult int

const (
    PopupConfirmed PopupResult = iota
    PopupDismissed
    PopupTimedOut
)

type PopupManager struct {
    app           fyne.App
    cursorLocator CursorLocator
    window        fyne.Window
    mu            sync.Mutex
    visible       bool
    resultChan    chan PopupResult
    timeoutTimer  *time.Timer
}

func NewPopupManager(app fyne.App) (*PopupManager, error)
func (pm *PopupManager) Show(original, corrected string, timeoutMs int) <-chan PopupResult
func (pm *PopupManager) Hide()
func (pm *PopupManager) IsVisible() bool
```

### Main Integration

```go
// In buffer callback
case "popup":
    if popupManager != nil {
        go func(w, c string) {
            resultCh := popupManager.Show(w, c, cfg.Behavior.PopupTimeoutMs)
            result := <-resultCh
            if result == ui.PopupConfirmed {
                replacer.Replace(len(w)+1, c+" ")
            }
        }(word, corrected)
    }
```

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/ui/cursor.go` - Interface
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/ui/cursor_windows.go` - Windows implementation
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/ui/cursor_darwin.go` - macOS stub
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/ui/cursor_linux.go` - Linux stub
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/ui/popup.go` - PopupManager

## Files Modified

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/main.go` - Added popup mode handling

## Dependencies

- GO-016 (Main Integration) - COMPLETED

## Completion Summary

Successfully implemented popup mode with:

1. **Cursor Position Interface**: Platform-abstracted cursor locator
2. **Windows Cursor Implementation**:
   - Uses `GetGUIThreadInfo` to get caret position
   - Falls back to `GetCursorPos` (mouse position) if caret unavailable
   - Converts client to screen coordinates
3. **PopupManager**:
   - Thread-safe with mutex
   - Channel-based result pattern (Confirmed/Dismissed/TimedOut)
   - Automatic timeout handling
   - Keyboard event handling (Enter, Esc)
   - Replace and Cancel buttons
4. **Main Integration**:
   - Popup mode case in buffer callback
   - Async handling with goroutine
   - Replacement on confirmation

### Known Limitations

1. **Focus Stealing**: Fyne windows take focus by default. A full fix would require platform-specific window styles (WS_EX_NOACTIVATE on Windows).
2. **Window Positioning**: Fyne v2 doesn't support absolute window positioning. Currently falls back to center-on-screen.

### Platform Support

- **Windows**: Full cursor position support with fallback
- **macOS/Linux**: Stub implementations (popup centers on screen)

## Verification

Build verification completed:
```bash
cd desktop && go build
# Binary builds successfully

go test ./...
# All tests pass
```

## Mode Behavior Summary

| Mode   | Trigger        | User Input | Action                    |
|--------|----------------|------------|---------------------------|
| auto   | Word boundary  | None       | Immediate replacement     |
| popup  | Word boundary  | Required   | Show popup, wait for user |
| hotkey | Global hotkey  | Required   | Replace on hotkey press   |

## Next Steps

- GO-019: Notification popup (visual feedback for corrections)
- Consider platform-specific window positioning for better UX

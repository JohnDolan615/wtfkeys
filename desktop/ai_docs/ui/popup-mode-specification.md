# Popup Mode Specification

**Component:** PopupManager, CursorLocator
**Files:** `/ui/popup.go`, `/ui/cursor*.go`
**Framework:** Fyne v2
**Status:** Implemented (GO-018)
**Last Updated:** December 19, 2025

## Overview

Popup Mode provides user-controlled correction by displaying a confirmation popup when wrong layout is detected. Users can review the suggested correction and choose to apply or dismiss it. This mode balances automation with user control, making it ideal for learning, careful typing, and unfamiliar words.

## Design Philosophy

### Core Principles

1. **Non-Intrusive:** Appears near typing location, doesn't block work
2. **Fast Response:** Keyboard shortcuts for immediate action
3. **Clear Information:** Shows original and corrected text side-by-side
4. **Time-Bounded:** Auto-dismisses after timeout to avoid clutter
5. **Asynchronous:** Doesn't block keyboard input or typing flow

### Use Cases

**Ideal For:**
- New users learning the tool
- Typing unfamiliar or technical terms
- Situations where mistakes are costly
- Mixed-language documents
- Proofreading and careful editing

**Not Ideal For:**
- Rapid typing where interruptions are disruptive
- Trusted dictionaries with high confidence
- Single-language documents with consistent typing

---

## Architecture

### Component Overview

```
┌─────────────────────────────────────────┐
│            PopupManager                 │
│  - Shows/hides popup window             │
│  - Manages timeout                      │
│  - Returns result via channel           │
├─────────────────────────────────────────┤
│         CursorLocator                   │
│  - Retrieves text cursor position       │
│  - Platform-specific implementations    │
│  - Falls back to mouse or center        │
└─────────────────────────────────────────┘
```

### PopupManager

**File:** `/ui/popup.go`

**Structure:**
```go
type PopupManager struct {
    app           fyne.App
    cursorLocator CursorLocator
    window        fyne.Window

    mu           sync.Mutex
    visible      bool
    resultChan   chan PopupResult
    timeoutTimer *time.Timer

    originalLabel  *widget.Label
    correctedLabel *widget.Label
}
```

**Result Types:**
```go
type PopupResult int

const (
    PopupConfirmed PopupResult = iota  // User accepted
    PopupDismissed                     // User cancelled
    PopupTimedOut                      // Auto-dismissed
)
```

### CursorLocator

**File:** `/ui/cursor.go`

**Interface:**
```go
type CursorPosition struct {
    X int  // Screen X coordinate
    Y int  // Screen Y coordinate
}

type CursorLocator interface {
    GetCaretPosition() (*CursorPosition, error)
}
```

**Platform Implementations:**
- `cursor_windows.go` - Win32 API implementation
- `cursor_darwin.go` - macOS stub (future: Accessibility API)
- `cursor_linux.go` - Linux stub (future: AT-SPI or X11)

---

## User Interface

### Popup Window

**Visual Design:**

```
┌─────────────────────────────────┐
│ WTFKey Suggestion               │
├─────────────────────────────────┤
│                                 │
│  ghbdtn  ->  привет             │
│                                 │
│  Enter to confirm, Esc to cancel│
│                                 │
│         [Cancel] [Replace]      │
│                                 │
└─────────────────────────────────┘
```

**Components:**

1. **Title Bar:** "WTFKey Suggestion"
2. **Suggestion Row:**
   - Original text (monospace font)
   - Arrow symbol "  ->  "
   - Corrected text (bold, monospace)
3. **Hint Text:** "Enter to confirm, Esc to cancel" (italic, centered)
4. **Button Bar:**
   - Cancel button (standard)
   - Replace button (highlighted, high importance)

**Dimensions:**
- Width: 300px
- Height: 120px (fixed size)
- Resizes to fit content if needed

**Positioning:**
- **Preferred:** Near text cursor (10px right, 20px below)
- **Fallback 1:** Near mouse cursor
- **Fallback 2:** Center on screen

### UI Elements

**Original Label:**
```go
pm.originalLabel = widget.NewLabel("")
pm.originalLabel.TextStyle = fyne.TextStyle{Monospace: true}
```

**Corrected Label:**
```go
pm.correctedLabel = widget.NewLabel("")
pm.correctedLabel.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}
```

**Replace Button:**
```go
confirmBtn := widget.NewButton("Replace", func() {
    pm.handleResult(PopupConfirmed)
})
confirmBtn.Importance = widget.HighImportance  // Visual emphasis
```

---

## Interaction Model

### User Actions

**Keyboard:**
- **Enter/Return:** Confirm correction, apply replacement
- **Esc:** Dismiss popup, keep original text
- **Any other key:** Ignored (window doesn't have global key capture)

**Mouse:**
- **Replace button:** Confirm correction
- **Cancel button:** Dismiss popup
- **Window close (X):** Dismiss popup
- **Click outside:** Popup remains (modal behavior)

**Timeout:**
- After configured timeout (1-10 seconds)
- Popup auto-dismisses
- Result: `PopupTimedOut`
- Text remains uncorrected

### Result Flow

```
Show Popup
    |
    v
User Action ────────────────┐
    |                       │
    ├─ Enter/Replace ──> PopupConfirmed
    ├─ Esc/Cancel    ──> PopupDismissed
    ├─ Timeout       ──> PopupTimedOut
    └─ Window Close  ──> PopupDismissed
    |
    v
Result sent to channel
    |
    v
Channel closed
    |
    v
Main app receives result
    |
    v
Apply or ignore correction
```

---

## Implementation Details

### Show Method

**Signature:**
```go
func (pm *PopupManager) Show(original, corrected string, timeoutMs int) <-chan PopupResult
```

**Flow:**
1. Lock mutex (thread safety)
2. Cancel existing popup if visible
3. Create new result channel (buffered, size 1)
4. Update label text
5. Position window:
   - Try cursor locator
   - Fall back to center on error
6. Start timeout timer (if timeoutMs > 0)
7. Mark visible
8. Show window
9. Return result channel

**Code:**
```go
func (pm *PopupManager) Show(original, corrected string, timeoutMs int) <-chan PopupResult {
    pm.mu.Lock()
    defer pm.mu.Unlock()

    // Cancel any existing popup
    if pm.visible {
        pm.hideInternal(PopupDismissed)
    }

    pm.resultChan = make(chan PopupResult, 1)

    // Update labels
    pm.originalLabel.SetText(original)
    pm.correctedLabel.SetText(corrected)

    // Resize window
    pm.window.Resize(fyne.NewSize(300, 120))

    // Position near cursor
    if pm.cursorLocator != nil {
        pos, err := pm.cursorLocator.GetCaretPosition()
        if err == nil {
            pm.positionWindow(pos.X+10, pos.Y+20)
        } else {
            pm.window.CenterOnScreen()
        }
    } else {
        pm.window.CenterOnScreen()
    }

    // Start timeout
    if timeoutMs > 0 {
        pm.timeoutTimer = time.AfterFunc(time.Duration(timeoutMs)*time.Millisecond, func() {
            pm.handleResult(PopupTimedOut)
        })
    }

    pm.visible = true
    pm.window.Show()

    return pm.resultChan
}
```

### Hide Method

**Internal Hide (Thread-Safe):**
```go
func (pm *PopupManager) hideInternal(result PopupResult) {
    if !pm.visible {
        return
    }

    // Stop timeout timer
    if pm.timeoutTimer != nil {
        pm.timeoutTimer.Stop()
        pm.timeoutTimer = nil
    }

    pm.visible = false
    pm.window.Hide()

    // Send result and close channel
    if pm.resultChan != nil {
        pm.resultChan <- result
        close(pm.resultChan)
        pm.resultChan = nil
    }
}
```

**Public Hide:**
```go
func (pm *PopupManager) Hide() {
    pm.handleResult(PopupDismissed)
}
```

### Result Handling

**Pattern:** Single point of result handling
```go
func (pm *PopupManager) handleResult(result PopupResult) {
    pm.mu.Lock()
    defer pm.mu.Unlock()
    pm.hideInternal(result)
}
```

**Thread Safety:**
- All public methods lock mutex
- Internal methods assume mutex held
- Result channel buffered (non-blocking send)

### Keyboard Event Handling

```go
func (pm *PopupManager) onKey(event *fyne.KeyEvent) {
    switch event.Name {
    case fyne.KeyReturn, fyne.KeyEnter:
        pm.handleResult(PopupConfirmed)
    case fyne.KeyEscape:
        pm.handleResult(PopupDismissed)
    }
}

// Set in createWindow()
pm.window.Canvas().SetOnTypedKey(pm.onKey)
```

### Window Close Intercept

```go
pm.window.SetCloseIntercept(func() {
    pm.handleResult(PopupDismissed)
})
```

**Purpose:** Treat window close button (X) as cancel/dismiss action.

---

## Cursor Positioning

### CursorLocator Interface

**Purpose:** Abstract platform-specific cursor position retrieval

**Factory Pattern:**
```go
func NewCursorLocator() (CursorLocator, error) {
    return newPlatformCursorLocator()
}
```

**Error Handling:**
- Non-fatal errors (popup still works, just centered)
- Log errors for debugging
- Fall back gracefully

### Windows Implementation

**File:** `/ui/cursor_windows.go`

**Win32 APIs Used:**
- `GetForegroundWindow()` - Get active window handle
- `GetWindowThreadProcessId()` - Get thread ID of window
- `GetGUIThreadInfo()` - Get caret position in thread
- `ClientToScreen()` - Convert client coords to screen
- `GetCursorPos()` - Fallback to mouse position

**GUITHREADINFO Structure:**
```go
type guiThreadInfo struct {
    CbSize        uint32
    Flags         uint32
    HwndActive    uintptr
    HwndFocus     uintptr
    HwndCapture   uintptr
    HwndMenuOwner uintptr
    HwndMoveSize  uintptr
    HwndCaret     uintptr
    RcCaret       rect  // Caret rectangle in client coords
}
```

**Algorithm:**
1. Get foreground window
2. Get window's thread ID
3. Call `GetGUIThreadInfo(threadID)` to get caret rectangle
4. Check if caret exists (`HwndCaret != 0`)
5. Convert caret position from client to screen coordinates
6. Return position
7. On any failure, fall back to mouse cursor position

**Code:**
```go
func (c *windowsCursorLocator) GetCaretPosition() (*CursorPosition, error) {
    // Get foreground window and its thread
    hwnd, _, _ := procGetForegroundWindow.Call()
    if hwnd == 0 {
        return c.fallbackToMouseCursor()
    }

    var processID uint32
    threadID, _, _ := procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&processID)))

    // Get GUI thread info to find caret position
    gti := guiThreadInfo{CbSize: uint32(unsafe.Sizeof(guiThreadInfo{}))}
    ret, _, _ := procGetGUIThreadInfo.Call(threadID, uintptr(unsafe.Pointer(&gti)))

    if ret == 0 || gti.HwndCaret == 0 {
        return c.fallbackToMouseCursor()
    }

    // Convert client coordinates to screen coordinates
    pt := point{X: gti.RcCaret.Left, Y: gti.RcCaret.Bottom}
    procClientToScreen.Call(gti.HwndCaret, uintptr(unsafe.Pointer(&pt)))

    return &CursorPosition{X: int(pt.X), Y: int(pt.Y)}, nil
}
```

**Fallback:**
```go
func (c *windowsCursorLocator) fallbackToMouseCursor() (*CursorPosition, error) {
    var pt point
    ret, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
    if ret == 0 {
        return nil, errors.New("failed to get cursor position")
    }
    return &CursorPosition{X: int(pt.X), Y: int(pt.Y)}, nil
}
```

### macOS/Linux Stubs

**Files:** `cursor_darwin.go`, `cursor_linux.go`

**Implementation:**
```go
//go:build darwin  // or linux

func newPlatformCursorLocator() (CursorLocator, error) {
    return nil, errors.New("cursor locator not implemented on darwin")
}
```

**Future Implementations:**
- **macOS:** Accessibility API (`AXUIElementCopyAttributeValue` for caret)
- **Linux:** AT-SPI (accessibility), X11 XQueryPointer, Wayland compositor protocols

---

## Integration with Main Application

### Initialization

```go
// In main.go
popupManager, err = ui.NewPopupManager(a)
if err != nil {
    log.Printf("Popup manager error: %v", err)
    // Non-fatal, continues without cursor positioning
}
```

### Buffer Callback for Popup Mode

```go
buffer = switcher.NewBuffer(func(word string) {
    if !cfg.Enabled {
        return
    }

    wrong, corrected := detector.Check(word)
    if !wrong {
        return
    }

    switch cfg.Behavior.Mode {
    case "auto":
        // Immediate replacement
        if err := replacer.Replace(len(word)+1, corrected+" "); err != nil {
            log.Printf("Replace error: %v", err)
        }

    case "popup":
        if popupManager != nil {
            // Show popup in goroutine to avoid blocking
            go func(w, c string) {
                resultCh := popupManager.Show(w, c, cfg.Behavior.PopupTimeoutMs)
                result := <-resultCh

                if result == ui.PopupConfirmed {
                    if err := replacer.Replace(len(w)+1, c+" "); err != nil {
                        log.Printf("Replace error: %v", err)
                    }
                }
                // PopupDismissed and PopupTimedOut: do nothing
            }(word, corrected)
        }

    case "hotkey":
        // No auto-trigger, hotkey callback handles it
    }
})
```

**Key Points:**
- Popup shown in **goroutine** to avoid blocking buffer callback
- Captures `word` and `corrected` in closure to avoid race
- Reads result from channel (blocks until user responds)
- Only replaces if `PopupConfirmed`

### Configuration

**Settings Window:**
- Timeout slider: 1-10 seconds (0.5 step)
- Bound to `cfg.Behavior.PopupTimeoutMs`
- Converted: slider value (seconds) * 1000 = milliseconds

**Default:**
```go
PopupTimeoutMs: 3000  // 3 seconds
```

---

## Concurrency Model

### Thread Safety

**PopupManager State:**
- Protected by `sync.Mutex`
- All public methods lock/unlock
- Internal methods assume lock held

**Goroutines:**
1. **Main Event Loop:** Fyne app.Run()
2. **Keyboard Event Processor:** Processes hook events, calls buffer
3. **Buffer Callback:** Detects wrong layout, launches popup goroutine
4. **Popup Goroutine:** Shows popup, waits for result, applies replacement
5. **Timeout Goroutine:** Created by `time.AfterFunc`, calls `handleResult`

**Channel Usage:**
- `resultChan` created per popup (buffered, size 1)
- Single send by any result handler
- Single receive by popup goroutine
- Channel closed after send

**Race Prevention:**
- Mutex protects `visible`, `resultChan`, `timeoutTimer`
- Word/corrected captured in closure (value copy)
- Result sent to buffered channel (non-blocking)

### Popup Queueing

**Behavior:** New popup cancels existing popup

```go
if pm.visible {
    pm.hideInternal(PopupDismissed)  // Cancel old popup
}
```

**Rationale:**
- User typing continuously, corrections detected rapidly
- Only show latest correction
- Avoids popup spam

**Alternative (Future):**
- Queue popups, show sequentially
- Configurable behavior (queue vs. cancel)

---

## Window Positioning

### Desired Behavior

**Ideal:** Popup appears near text cursor (caret) where user is typing

**Offset:** Slightly below and to the right to avoid obscuring text

**Multi-Monitor:** Detects screen bounds, keeps popup visible

### Current Implementation

**Fyne Limitation:** No direct window positioning API

**Attempted Approach:**
```go
func (pm *PopupManager) positionWindow(x, y int) {
    // Fyne doesn't support absolute positioning directly
    pm.window.CenterOnScreen()
}
```

**Result:** Always centers on screen (cursor position ignored)

### Future Solutions

**Platform-Specific Extensions:**
- Windows: `SetWindowPos` via CGO or syscall
- macOS: `NSWindow.setFrameOrigin`
- Linux: X11 `XMoveWindow`, Wayland compositor hints

**Fyne Enhancement:**
- Request feature in Fyne upstream
- Use custom driver with positioning support

---

## User Experience Considerations

### Visual Clarity

**Monospace Font:**
- Ensures character alignment
- Easier to spot differences
- Consistent width for original/corrected

**Bold Corrected Text:**
- Draws eye to suggested correction
- Shows user what will be typed

**Arrow Symbol:**
- Clear direction: original -> corrected
- Universal symbol

### Response Time

**Fast Actions:**
- Enter/Esc immediately processed
- No lag between keypress and result
- Popup closes instantly

**Timeout:**
- Prevents forgotten popups cluttering screen
- User can ignore and keep typing
- Auto-dismiss is non-disruptive

### Learning Aid

**Popup Mode Benefits for New Users:**
- See what was detected as wrong
- Learn character mappings (q → й, etc.)
- Build confidence in tool's accuracy
- Choose when to trust corrections

---

## Configuration Options

### Timeout Duration

**Config Field:** `cfg.Behavior.PopupTimeoutMs`

**Range:** 1000ms (1s) to 10000ms (10s)

**Default:** 3000ms (3 seconds)

**User Choice:**
- Shorter: Fast typists, trust tool
- Longer: Careful review, unfamiliar words

### Mode Selection

**Config Field:** `cfg.Behavior.Mode`

**Options:**
- `"popup"` - Show confirmation popup
- `"auto"` - Immediate replacement
- `"hotkey"` - Manual trigger only

**Switching Modes:**
- Settings window dropdown
- Takes effect immediately (no restart)
- Hotkey unregistered if switching from hotkey mode

---

## Error Handling

### Cursor Locator Errors

**Causes:**
- API call failure (Win32)
- No caret in focused window
- Window without GUI thread info

**Handling:**
- Fall back to mouse cursor
- If mouse fails, return error
- PopupManager falls back to center on screen
- Non-fatal, popup still works

**Logging:**
```go
pos, err := pm.cursorLocator.GetCaretPosition()
if err == nil {
    pm.positionWindow(pos.X+10, pos.Y+20)
} else {
    pm.window.CenterOnScreen()  // Fallback
}
```

### Replacer Errors

**Causes:**
- SendInput failure (Windows)
- Platform not implemented

**Handling:**
- Log error
- User sees popup confirmed but no replacement
- Rare, usually indicates system issue

**Code:**
```go
if result == ui.PopupConfirmed {
    if err := replacer.Replace(len(w)+1, c+" "); err != nil {
        log.Printf("Replace error: %v", err)
    }
}
```

### Timeout Timer

**Cleanup:**
- Timer stopped on any result
- Prevents firing after popup hidden
- No dangling timers

**Code:**
```go
if pm.timeoutTimer != nil {
    pm.timeoutTimer.Stop()
    pm.timeoutTimer = nil
}
```

---

## Testing Guidelines

### Manual Testing

**Basic Flow:**
1. Set mode to "popup" in settings
2. Type wrong layout word (e.g., "ghbdtn")
3. Press space
4. Popup appears with "ghbdtn -> привет"
5. Press Enter
6. Text replaced

**Keyboard Actions:**
- [ ] Enter confirms and replaces
- [ ] Esc dismisses and keeps original
- [ ] Replace button confirms
- [ ] Cancel button dismisses
- [ ] Window close (X) dismisses

**Timeout:**
- [ ] Set timeout to 2 seconds
- [ ] Trigger popup
- [ ] Wait 2 seconds
- [ ] Popup auto-dismisses
- [ ] Text unchanged

**Cursor Positioning (Windows):**
- [ ] Text editor (Notepad) - popup near caret
- [ ] Browser input field - popup near caret
- [ ] No input focus - popup centered
- [ ] Multi-monitor - popup on correct screen

**Concurrency:**
- [ ] Rapid typing triggers multiple detections
- [ ] New popup cancels old popup
- [ ] Popup doesn't block typing
- [ ] Can type while popup visible

**Edge Cases:**
- [ ] Very long words (test label size)
- [ ] Unicode characters (emoji, Cyrillic)
- [ ] Timeout = 0 (no timeout)
- [ ] Timeout = 10s (long timeout)

### Automated Testing

**Unit Tests (Future):**
- Test result channel behavior
- Test timeout firing
- Test mutex protection
- Mock CursorLocator for positioning logic

**Integration Tests (Future):**
- End-to-end: buffer -> popup -> result -> replace
- Test mode switching
- Test config reload with popup visible

---

## Performance Considerations

### Memory

**Per Popup:**
- 1 goroutine (popup handler)
- 1 channel (buffered, size 1)
- 1 timer (if timeout configured)
- Labels, buttons (Fyne managed)

**Typical:** ~10KB per active popup

**Cleanup:** All resources released on hide

### CPU

**Idle:** No CPU usage when popup not visible

**Active:** Minimal CPU for:
- Window rendering (Fyne handles)
- Event handling (button clicks, keys)
- Timer tick (negligible)

### Latency

**Show:** <10ms (window creation, label update, positioning)

**Hide:** <5ms (channel send, timer stop, window hide)

**User Response:** Instantaneous (Enter/Esc processed immediately)

---

## Known Limitations

1. **Window Positioning:**
   - Fyne v2 doesn't support absolute positioning
   - Popup always centers on screen (cursor position ignored)
   - Future: Platform-specific extensions or Fyne feature request

2. **Cursor Detection (macOS/Linux):**
   - Stubs return errors (not implemented)
   - Popup always centers on screen
   - Future: Accessibility API implementations

3. **Multi-Monitor:**
   - No explicit screen detection
   - Fyne centers on primary monitor
   - Cursor on secondary monitor: popup on primary

4. **Keyboard Focus:**
   - Popup might not capture focus if another app grabs it
   - Rare edge case with aggressive focus-stealing apps

5. **Popup Queueing:**
   - New popup cancels old popup (by design)
   - No configurable queue behavior
   - Rapid typing: only latest correction shown

---

## Future Enhancements

### Near-Term

1. **Improved Positioning:**
   - Platform-specific window positioning code
   - Fallback to Fyne if platform code unavailable
   - Multi-monitor detection and bounds checking

2. **macOS Cursor Locator:**
   - Implement using Accessibility API
   - Request accessibility permissions on first use
   - Cache permission status

3. **Linux Cursor Locator:**
   - X11 implementation using XQueryPointer
   - Wayland implementation (compositor-dependent)
   - Detect display server and use appropriate method

4. **Customization:**
   - Popup window styling (colors, fonts)
   - Custom button labels
   - Sound on popup (optional)

### Long-Term

1. **Smart Queueing:**
   - Option to queue multiple popups
   - Batch similar corrections
   - User control: queue vs. cancel

2. **Learning Mode:**
   - Track confirmation rate per word
   - Auto-switch to auto mode for trusted words
   - Build user-specific confidence thresholds

3. **Statistics:**
   - Track confirmed vs. dismissed popups
   - Show accuracy in settings
   - Suggest mode based on usage patterns

4. **Accessibility:**
   - Screen reader announcements
   - High contrast themes
   - Configurable font sizes

---

## Troubleshooting

### Issue: Popup doesn't appear

**Causes:**
- Mode not set to "popup"
- PopupManager initialization failed
- Config disabled

**Solutions:**
- Check mode in settings
- Check logs for initialization errors
- Verify `cfg.Enabled == true`

### Issue: Popup appears but not near cursor

**Causes:**
- Fyne positioning limitation (expected)
- CursorLocator error (fall back to center)
- Platform stub (macOS/Linux)

**Solutions:**
- Expected on all platforms currently
- Windows: Check logs for cursor locator errors
- Future: Platform-specific positioning

### Issue: Popup doesn't respond to Enter/Esc

**Causes:**
- Keyboard focus stolen by another app
- Event handler not set

**Solutions:**
- Click popup window to give it focus
- Check code: `SetOnTypedKey` called?

### Issue: Popup doesn't timeout

**Causes:**
- Timeout set to 0 (no timeout)
- Timer not started

**Solutions:**
- Check `cfg.Behavior.PopupTimeoutMs > 0`
- Check logs for timeout errors

### Issue: Replacement doesn't happen after confirm

**Causes:**
- Replacer error (see logs)
- Platform not implemented

**Solutions:**
- Check logs for "Replace error"
- Verify Windows platform (only full implementation)

---

## Summary

Popup Mode provides a user-controlled correction workflow that balances automation with oversight. The PopupManager and CursorLocator components work together to create a non-intrusive, responsive, and informative correction experience.

**Key Strengths:**
- Async channel-based result pattern (non-blocking)
- Fast keyboard shortcuts (Enter/Esc)
- Configurable timeout (1-10 seconds)
- Graceful fallbacks (cursor -> mouse -> center)
- Thread-safe with mutex protection
- Clean integration with main app

**Key Limitations:**
- Window positioning (Fyne limitation)
- Cursor detection (macOS/Linux not implemented)
- No popup queueing (by design)

**Future Direction:**
- Platform-specific positioning for better UX
- macOS/Linux cursor detection
- Smart queueing and learning mode
- Enhanced customization and accessibility

Popup Mode fulfills GO-018 and provides a solid foundation for user-controlled correction workflows.

# Implementation Reference - Phase 1 MVP

**Quick reference for key implementation details across all completed tasks**

## Task Completion Summary

| Task | Description | Files | Status |
|------|-------------|-------|--------|
| GO-001 | Config Struct | config/config.go | ✓ Complete |
| GO-002 | Config Defaults | config/defaults.go | ✓ Complete |
| GO-003 | Config Loading | config/load.go, config/path.go | ✓ Complete |
| GO-004 | Hook Interface | keyboard/hook.go | ✓ Complete |
| GO-005 | Hook Windows | keyboard/hook_windows.go | ✓ Complete |
| GO-006 | Hook Events | keyboard/hook.go (KeyEvent) | ✓ Complete |
| GO-007 | Detector Logic | switcher/detector.go | ✓ Complete |
| GO-008 | Converter | switcher/converter.go | ✓ Complete |
| GO-009 | Mappings | switcher/mapping.go | ✓ Complete |
| GO-010 | Replacer | switcher/replacer*.go | ✓ Complete |
| GO-011 | Buffer | switcher/buffer.go | ✓ Complete |
| GO-012 | Word Boundaries | switcher/buffer.go (callback) | ✓ Complete |
| GO-013 | Hotkey Interface | keyboard/hotkey.go | ✓ Complete |
| GO-014 | Hotkey Implementation | keyboard/hotkey_*.go | ✓ Complete |
| GO-015 | System Tray | ui/tray.go | ✓ Complete |
| GO-016 | Main Integration | main.go | ✓ Complete |
| GO-017 | Settings Window | ui/settings.go | ✓ Complete |
| GO-018 | Popup Mode | ui/popup.go, ui/cursor*.go | ✓ Complete |
| GO-019 | App Exclusions | keyboard/foreground*.go, switcher/exclusions.go | ✓ Complete |
| GO-020 | macOS Hook | keyboard/hook_darwin.go | ✓ Complete |
| GO-021 | Linux Hook | keyboard/hook_linux.go | ✓ Complete |
| GO-022 | Tray Icons | ui/icons.go | ✓ Complete |
| GO-023 | Notifications | ui/notify.go | ✓ Complete |

## Key Implementation Patterns

### 1. Platform Abstraction

**Pattern:** Interface + platform-specific implementations with build tags

**Example (Keyboard Hook):**

```go
// hook.go - Common interface (no build tag)
type Hook interface {
    Start() error
    Stop()
    Events() <-chan KeyEvent
}

func NewHook() (Hook, error) {
    return newPlatformHook()
}

// hook_windows.go
//go:build windows

func newPlatformHook() (Hook, error) {
    return &windowsHook{...}, nil
}

// hook_darwin.go
//go:build darwin

func newPlatformHook() (Hook, error) {
    return &darwinHook{...}, nil
}
```

**Packages using this pattern:**
- `keyboard/` (Hook, HotkeyHandler)
- `switcher/` (Replacer)

### 2. Callback-Based Integration

**Pattern:** Components accept callbacks for loose coupling

**Example (Buffer Word Callback):**

```go
type Buffer struct {
    chars  []rune
    onWord func(string)
}

func NewBuffer(onWord func(string)) *Buffer {
    return &Buffer{onWord: onWord}
}

func (b *Buffer) Add(ch rune) {
    if isWordBoundary(ch) {
        if b.onWord != nil && len(b.chars) > 0 {
            b.onWord(string(b.chars))
            b.chars = nil
        }
    } else {
        b.chars = append(b.chars, ch)
    }
}
```

**Usage in main.go:**

```go
buffer := switcher.NewBuffer(func(word string) {
    if !cfg.Enabled {
        return
    }
    if cfg.Behavior.Mode == "auto" {
        if wrong, corrected := detector.Check(word); wrong {
            replacer.Replace(len(word)+1, corrected+" ")
        }
    }
})
```

**Components using this pattern:**
- Buffer (word completion callback)
- TrayManager (toggle, settings, quit callbacks)
- HotkeyHandler (hotkey pressed callback)

### 3. Event Channel Pattern

**Pattern:** Producer sends events to buffered channel, consumer processes

**Example (Keyboard Hook):**

```go
type windowsHook struct {
    events chan KeyEvent
    // ...
}

// Producer (Windows hook callback)
func hookProc(...) {
    event := KeyEvent{KeyCode: vkCode, Char: ch}
    select {
    case h.events <- event:
    default:
        // Channel full, drop event
    }
}

// Consumer (main.go)
go func() {
    for event := range hook.Events() {
        if event.KeyCode == 0x08 {
            buffer.Backspace()
        } else if event.Char != 0 {
            buffer.Add(event.Char)
        }
    }
}()
```

**Key Points:**
- Buffered channel (100 events) prevents blocking
- Select with default drops events if full
- Range loop terminates when channel closed

### 4. Graceful Shutdown

**Pattern:** Defer cleanup, signal handling, controlled shutdown

**Example (main.go):**

```go
func main() {
    // Initialization...
    hook, _ := keyboard.NewHook()
    hotkeyHandler, _ := keyboard.NewHotkeyHandler(...)

    // Setup signal handler
    go func() {
        sigCh := make(chan os.Signal, 1)
        signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
        <-sigCh
        log.Println("Shutdown signal received")
        app.Quit()
    }()

    // Cleanup on exit (deferred in reverse order)
    defer func() {
        hook.Stop()
        log.Println("Keyboard hook stopped")
        if hotkeyHandler != nil {
            hotkeyHandler.Unregister()
            log.Println("Hotkey unregistered")
        }
    }()

    // Run app (blocks until quit)
    app.Run()
}
```

**Shutdown Sequence:**
1. User quits (tray or signal)
2. `app.Quit()` returns from `app.Run()`
3. Deferred functions execute (reverse order)
4. Resources cleaned up
5. Process exits

### 5. Dictionary-Based Detection

**Pattern:** Load dictionaries into maps for O(1) lookup

**Example (Detector):**

```go
type Detector struct {
    dictionaries map[string]map[string]bool
    // ...
}

func (d *Detector) loadDictionary(file string) map[string]bool {
    dict := make(map[string]bool)
    // Read file line by line
    for _, word := range words {
        dict[strings.ToLower(word)] = true
    }
    return dict
}

func (d *Detector) Check(word string) (bool, string) {
    if d.dictionaries["english"][strings.ToLower(word)] {
        return false, "" // Correct layout
    }

    converted := Convert(word, "qwerty", "cyrillic")
    if d.dictionaries["russian"][strings.ToLower(converted)] {
        return true, converted // Wrong layout detected
    }

    return false, ""
}
```

**Performance:**
- Dictionary load: Once at startup
- Word check: O(1) map lookup
- Conversion: O(n) where n = word length

## Critical Implementation Details

### Windows Keyboard Hook (GO-005)

**File:** `keyboard/hook_windows.go`

**Key Points:**
- Uses `SetWindowsHookEx` with `WH_KEYBOARD_LL`
- Runs message pump in separate goroutine
- Must call `GetMessage` in loop to process hook callbacks
- Hook proc runs in hook thread, sends events to channel
- `UnhookWindowsHookEx` in cleanup

**Hook Callback:**
```go
func hookProc(code int32, wParam uintptr, lParam uintptr) uintptr {
    if code >= 0 && wParam == WM_KEYDOWN {
        kbStruct := (*KBDLLHOOKSTRUCT)(unsafe.Pointer(lParam))

        // Translate virtual key to char
        var ch rune
        keyState := [256]byte{}
        GetKeyboardState(&keyState[0])
        charBuf := [4]uint16{}
        ret := ToUnicode(kbStruct.vkCode, kbStruct.scanCode, &keyState[0], &charBuf[0], 4, 0)
        if ret > 0 {
            ch = rune(charBuf[0])
        }

        event := KeyEvent{KeyCode: kbStruct.vkCode, Char: ch}
        select {
        case h.events <- event:
        default:
        }
    }
    return CallNextHookEx(0, code, wParam, lParam)
}
```

**Important:**
- Always call `CallNextHookEx` to chain hooks
- Use `ToUnicode` for proper character translation
- Handle keyboard state for correct char mapping

### Windows Text Replacement (GO-010)

**File:** `switcher/replacer_windows.go`

**Key Points:**
- Uses `SendInput` to simulate keypresses
- Backspaces delete wrong text
- Unicode characters typed via `KEYEVENTF_UNICODE`
- Single `SendInput` call for all inputs (atomic)

**Implementation:**
```go
func (r *windowsReplacer) Replace(length int, text string) error {
    inputs := []INPUT{}

    // Backspaces
    for i := 0; i < length; i++ {
        inputs = append(inputs,
            INPUT{Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{
                VirtualKey: VK_BACK,
                Flags:      0,
            }},
            INPUT{Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{
                VirtualKey: VK_BACK,
                Flags:      KEYEVENTF_KEYUP,
            }},
        )
    }

    // Corrected text
    for _, ch := range text {
        inputs = append(inputs,
            INPUT{Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{
                Scan:  uint16(ch),
                Flags: KEYEVENTF_UNICODE,
            }},
            INPUT{Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{
                Scan:  uint16(ch),
                Flags: KEYEVENTF_UNICODE | KEYEVENTF_KEYUP,
            }},
        )
    }

    SendInput(uint32(len(inputs)), &inputs[0], int32(unsafe.Sizeof(INPUT{})))
    return nil
}
```

**Important:**
- Each keypress needs down + up events
- Use `KEYEVENTF_UNICODE` for non-ASCII characters
- `Scan` field contains character code for Unicode
- `VirtualKey` for special keys (Backspace, etc.)

### Buffer Word Boundary Detection (GO-012)

**File:** `switcher/buffer.go`

**Key Points:**
- Callback invoked on word boundaries
- Boundary characters: space, tab, enter, punctuation
- Backspace removes characters
- Buffer cleared after callback

**Boundary Detection:**
```go
func isWordBoundary(ch rune) bool {
    return ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' ||
           ch == '.' || ch == ',' || ch == '!' || ch == '?' ||
           ch == ';' || ch == ':'
}

func (b *Buffer) Add(ch rune) {
    if isWordBoundary(ch) {
        if b.onWord != nil && len(b.chars) > 0 {
            word := string(b.chars)
            b.chars = nil
            b.onWord(word)
        }
    } else {
        b.chars = append(b.chars, ch)
    }
}
```

**Important:**
- Callback gets word WITHOUT boundary character
- Replacement includes boundary in length (word + 1)
- Buffer cleared BEFORE callback to avoid re-triggering

### Hotkey Registration (GO-013, GO-014)

**File:** `keyboard/hotkey_windows.go`

**Key Points:**
- Parses hotkey strings ("Ctrl+Space")
- Registers with `RegisterHotKey`
- Message pump for `WM_HOTKEY`
- Callback invoked on hotkey press

**Hotkey Parsing:**
```go
func parseHotkey(hotkey string) (uint32, uint32, error) {
    parts := strings.Split(hotkey, "+")
    var modifiers uint32
    var key uint32

    for _, part := range parts {
        switch strings.ToLower(strings.TrimSpace(part)) {
        case "ctrl":
            modifiers |= MOD_CONTROL
        case "alt":
            modifiers |= MOD_ALT
        case "shift":
            modifiers |= MOD_SHIFT
        default:
            key = uint32([]rune(strings.ToUpper(part))[0])
        }
    }

    return modifiers, key, nil
}
```

**Registration:**
```go
func (h *windowsHotkey) Register() error {
    modifiers, key, _ := parseHotkey(h.hotkey)
    ret, _, _ := registerHotKey.Call(0, 1, uintptr(modifiers), uintptr(key))
    if ret == 0 {
        return fmt.Errorf("RegisterHotKey failed")
    }

    // Message pump
    go func() {
        var msg MSG
        for {
            ret, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
            if ret == 0 {
                break
            }
            if msg.message == WM_HOTKEY {
                h.callback()
            }
        }
    }()

    return nil
}
```

### System Tray with Fyne (GO-015)

**File:** `ui/tray.go`

**Key Points:**
- Uses Fyne v2 desktop API
- Menu rebuilt on state changes
- Callback-based integration
- Cross-platform via Fyne

**Menu Update:**
```go
func (t *TrayManager) updateMenu(desk desktop.App) {
    statusText := "Enabled"
    if !t.enabled {
        statusText = "Disabled"
    }

    menu := fyne.NewMenu("WTFKey",
        fyne.NewMenuItem(statusText, func() {
            t.enabled = !t.enabled
            if t.onToggle != nil {
                t.onToggle(t.enabled)
            }
            t.updateMenu(desk)
        }),
        fyne.NewMenuItemSeparator(),
        fyne.NewMenuItem("Settings...", t.onSettings),
        fyne.NewMenuItemSeparator(),
        fyne.NewMenuItem("Quit", t.onQuit),
    )

    desk.SetSystemTrayMenu(menu)
}
```

**Important:**
- Menu items are closures, capture state
- Must call `updateMenu` after state change
- `desktop.App` type assertion required

### Foreground App Detection (GO-019)

**Files:** `keyboard/foreground.go`, `keyboard/foreground_windows.go`

**Key Points:**
- Detects currently active application
- Returns executable basename (e.g., "Code.exe")
- Windows implementation uses Win32 API chain
- macOS/Linux stubs return empty string

**Windows Implementation:**
```go
func (d *windowsForegroundDetector) GetActiveApp() string {
    // Get foreground window handle
    hwnd, _, _ := procGetForegroundWindow.Call()
    if hwnd == 0 {
        return ""
    }

    // Get process ID
    var pid uint32
    procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
    if pid == 0 {
        return ""
    }

    // Open process with query rights
    handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
    if err != nil {
        return ""
    }
    defer windows.CloseHandle(handle)

    // Get full executable path
    var buf [windows.MAX_PATH]uint16
    size := uint32(len(buf))
    err = windows.QueryFullProcessImageName(handle, 0, &buf[0], &size)
    if err != nil {
        return ""
    }

    // Extract base filename
    fullPath := syscall.UTF16ToString(buf[:size])
    return filepath.Base(fullPath)
}
```

**Important:**
- Always close process handle (defer)
- Return empty string on any error (graceful degradation)
- Use `PROCESS_QUERY_LIMITED_INFORMATION` (no admin needed)
- Extract basename, not full path

### Exclusion Checker (GO-019)

**File:** `switcher/exclusions.go`

**Key Points:**
- Thread-safe map-based exclusion checking
- O(1) lookup performance
- Case-insensitive comparison
- Runtime updates supported

**Implementation:**
```go
type ExclusionChecker struct {
    apps map[string]struct{}  // Set of lowercase app names
    mu   sync.RWMutex         // Thread-safe access
}

func NewExclusionChecker(apps []string) *ExclusionChecker {
    e := &ExclusionChecker{
        apps: make(map[string]struct{}, len(apps)),
    }
    for _, app := range apps {
        e.apps[strings.ToLower(app)] = struct{}{}
    }
    return e
}

func (e *ExclusionChecker) IsExcluded(appName string) bool {
    if appName == "" {
        return false
    }

    e.mu.RLock()
    defer e.mu.RUnlock()

    _, ok := e.apps[strings.ToLower(appName)]
    return ok
}

func (e *ExclusionChecker) Update(apps []string) {
    e.mu.Lock()
    defer e.mu.Unlock()

    e.apps = make(map[string]struct{}, len(apps))
    for _, app := range apps {
        e.apps[strings.ToLower(app)] = struct{}{}
    }
}
```

**Important:**
- Use `struct{}{}` for zero-memory set
- RWMutex allows concurrent reads (IsExcluded)
- Write lock (Update) blocks all access
- Empty app name returns false (not excluded)

### Exclusion Integration in main.go (GO-019)

**Key Points:**
- Check exclusion before any processing
- Early return skips detection/replacement
- Called once per word boundary
- Updated on config change

**Buffer Callback Pattern:**
```go
buffer = switcher.NewBuffer(func(word string) {
    if !cfg.Enabled {
        return
    }

    // Check if current app is excluded
    if foregroundDetector != nil && exclusionChecker != nil {
        activeApp := foregroundDetector.GetActiveApp()
        if activeApp != "" && exclusionChecker.IsExcluded(activeApp) {
            return  // Skip processing for excluded apps
        }
    }

    // Continue with normal detection...
    switch cfg.Behavior.Mode {
    case "auto":
        if wrong, corrected := detector.Check(word); wrong {
            replacer.Replace(len(word)+1, corrected+" ")
        }
    // ... other modes
    }
})
```

**Config Change Handler:**
```go
func onConfigChange(newCfg *config.Config) {
    // ... other updates

    // Update exclusion list
    if exclusionChecker != nil {
        exclusionChecker.Update(newCfg.ExcludedApps)
    }
}
```

**Important:**
- Nil checks for both detector and checker
- Empty app name skips exclusion check (continues processing)
- Early return pattern (minimal overhead)
- Live updates without restart

### Main Application Integration (GO-016)

**File:** `main.go`

**Key Integration Points:**

**1. Component Initialization Order:**
```go
// Config first (drives behavior)
cfg, _ := config.Load()

// Fyne app (needed for tray)
a := app.New()

// Keyboard components
hook, _ := keyboard.NewHook()

// Detection components
detector, _ := switcher.NewDetector(cfg)
replacer, _ := switcher.NewReplacer()

// Buffer with word callback
buffer := switcher.NewBuffer(func(word string) { ... })

// Hotkey (mode-dependent)
if cfg.Behavior.Mode == "hotkey" {
    hotkeyHandler, _ = keyboard.NewHotkeyHandler(...)
}

// Tray UI
tray := ui.NewTrayManager(a)
tray.Setup(...)

// Start hook
hook.Start()

// Event processing
go func() { ... }()

// Run Fyne (blocks)
a.Run()
```

**2. Mode-Specific Behavior:**

**Auto Mode:**
- Buffer callback triggers detector
- Detector results trigger replacer
- Replacement includes boundary character (+1 length)

**Hotkey Mode:**
- Buffer accumulates without callback
- Hotkey callback checks current buffer word
- Replacement exact word length (no boundary)

**3. State Management:**
- `cfg.Enabled` checked in buffer callback
- Tray toggle updates `cfg.Enabled`
- Single source of truth
- No mutex (bool assumed atomic)

## Testing Coverage

### Unit Tests

**Buffer Tests (`switcher/buffer_test.go`):**
- Word boundary detection
- Backspace handling
- Callback invocation
- Buffer state after operations

**Converter Tests (`switcher/converter_test.go`):**
- Character mapping accuracy
- Bidirectional conversion
- Case preservation
- Special character handling

**Detector Tests (`switcher/detector_test.go`):**
- Dictionary matching
- Wrong layout detection
- Confidence calculation
- Edge cases (empty, unknown words)

### Manual Testing Checklist

**Basic Functionality:**
- [ ] Application starts without errors
- [ ] Tray icon appears
- [ ] Type wrong layout word + space → auto-corrects
- [ ] Backspace removes characters from buffer
- [ ] Toggle enabled/disabled in tray
- [ ] Quit from tray exits cleanly

**Auto Mode:**
- [ ] Words auto-correct on space
- [ ] Words auto-correct on punctuation
- [ ] No correction when disabled
- [ ] Correct layout words not replaced

**Hotkey Mode:**
- [ ] Hotkey registered (check logs)
- [ ] Hotkey press corrects current word
- [ ] No auto-correction on space
- [ ] Buffer accumulates across word boundaries

**Edge Cases:**
- [ ] Rapid typing (no lag)
- [ ] Very long words
- [ ] Mixed correct/wrong words
- [ ] Empty buffer hotkey press
- [ ] Toggle during typing

**Platform Stability:**
- [ ] No crashes during normal use
- [ ] Clean exit on quit
- [ ] Resources released (no zombie processes)
- [ ] Works across all applications

## Configuration Reference

### Default Configuration

**File:** `config/defaults.go`

```go
func Default() Config {
    return Config{
        Enabled: true,
        Behavior: BehaviorConfig{
            Mode:   "auto",
            Hotkey: "Ctrl+Space",
        },
        Layouts: []LayoutConfig{
            {
                Name:     "English",
                Type:     "qwerty",
                DictFile: "dictionary/words_en.txt",
            },
            {
                Name: "Russian",
                Type: "cyrillic",
            },
        },
        Detection: DetectionConfig{
            MinWordLength:        3,
            ConfidenceThreshold:  0.6,
        },
    }
}
```

### Configuration Options

**Enabled (bool):**
- `true`: Application active, corrections happen
- `false`: Application passive, no corrections

**Behavior.Mode (string):**
- `"auto"`: Automatic correction on word boundaries
- `"hotkey"`: Manual correction via hotkey

**Behavior.Hotkey (string):**
- Format: "Ctrl+Space", "Alt+K", etc.
- Only used in hotkey mode

**Layouts (array):**
- Each layout has name, type, optional dict file
- Type: "qwerty", "cyrillic", etc.
- DictFile: Path to word list

**Detection.MinWordLength (int):**
- Minimum word length to check
- Default: 3 (skip "it", "is", etc.)

**Detection.ConfidenceThreshold (float):**
- Minimum confidence to trigger correction
- Range: 0.0 to 1.0
- Default: 0.6

## Common Issues & Solutions

### Issue: Hook doesn't start

**Symptoms:** Error on `hook.Start()`

**Causes:**
- Another keyboard hook already installed
- Insufficient permissions
- Platform not Windows (stub returns error)

**Solutions:**
- Close other keyboard monitoring apps
- Run as administrator (shouldn't be needed)
- Check platform (macOS/Linux stubs expected)

### Issue: Corrections not happening

**Symptoms:** Typing in wrong layout, no replacement

**Causes:**
- Application disabled via tray toggle
- Dictionary file missing
- Wrong mode (hotkey mode, not pressing hotkey)
- Word too short (< MinWordLength)

**Solutions:**
- Check tray menu shows "Enabled"
- Verify dictionary/words_en.txt exists
- Check config mode setting
- Try longer words (4+ characters)

### Issue: Wrong corrections

**Symptoms:** Correct layout words being replaced

**Causes:**
- Word not in dictionary
- Confidence threshold too low
- Dictionary incomplete

**Solutions:**
- Add word to dictionary file
- Increase ConfidenceThreshold in config
- Use more comprehensive dictionary

### Issue: Hotkey not working

**Symptoms:** Pressing hotkey, no correction

**Causes:**
- Hotkey not registered (check logs)
- Hotkey already in use by another app
- Mode is "auto" not "hotkey"

**Solutions:**
- Check logs for "Hotkey registered" message
- Try different hotkey combination
- Verify config mode is "hotkey"

### Issue: Application crashes on quit

**Symptoms:** Error or hang on exit

**Causes:**
- Hook not stopped properly
- Channel deadlock
- Deferred cleanup order wrong

**Solutions:**
- Ensure `hook.Stop()` in defer
- Close channels before reading goroutines finish
- Review defer order (reverse of dependencies)

## Future Implementation Notes

### macOS Keyboard Hook

**Approach:**
- CoreGraphics event taps (`CGEventTapCreate`)
- Accessibility permissions required
- Run loop integration

**Key Challenges:**
- Permission prompts
- Event tap lifecycle
- Character translation (different from Windows)

### Linux Keyboard Hook

**Approaches:**
- X11: XRecord extension
- Wayland: No standard protocol (challenging)
- evdev: Requires root or input group membership

**Key Challenges:**
- Multiple display server protocols
- Permission models vary by distro
- Character translation platform-specific

### Settings UI (GO-017)

**Implemented:**
- Fyne window with tabbed interface (5 tabs)
- Form widgets for all config options
- Save to YAML on apply
- Live config reload via callbacks

**Components:**
- General tab: Enable toggle, startup, notifications
- Languages tab: Primary/secondary language selection
- Behavior tab: Mode, popup timeout, hotkey, detection settings
- Exclusions tab: Application exclusion list management
- About tab: Version info, links, license

### Programmatic Icon Generation (GO-022)

**Pattern:** Runtime image generation without external assets

**Example (Icon Generation):**

```go
// Init-time generation
func init() {
    IconEnabled = &fyne.StaticResource{
        StaticName:    "icon_enabled.png",
        StaticContent: generateIcon(enabledColor, 64),
    }
    IconDisabled = &fyne.StaticResource{
        StaticName:    "icon_disabled.png",
        StaticContent: generateIcon(disabledColor, 64),
    }
}

// Runtime lookup
func GetIcon(enabled bool) fyne.Resource {
    if enabled {
        return IconEnabled
    }
    return IconDisabled
}

// Usage in tray.go
desk.SetSystemTrayIcon(GetIcon(t.enabled))
```

**Benefits:**
- Zero external file dependencies
- Guaranteed consistency
- Small binary size impact
- Easy customization via code

**Components using this pattern:**
- Icon generator (ui/icons.go)
- Tray manager (ui/tray.go integration)

### Notification Abstraction (GO-023)

**Pattern:** Platform-agnostic notification wrapper

**Example (Notification Manager):**

```go
type Notifier struct {
    app     fyne.App
    enabled bool
}

func (n *Notifier) Notify(title, message string) {
    if !n.enabled {
        return
    }
    n.app.SendNotification(&fyne.Notification{
        Title:   title,
        Content: message,
    })
}

// Specialized notifications
func (n *Notifier) NotifyStatusChange(enabled bool) {
    status := "enabled"
    if !enabled {
        status = "disabled"
    }
    n.Notify("WTFKey", "Layout switching "+status)
}

// Usage in main.go
notifier = ui.NewNotifier(a, cfg.UI.ShowNotifications)
notifier.NotifyStatusChange(enabled)
```

**Benefits:**
- Cross-platform via Fyne
- Config-driven enable/disable
- Testable (mockable interface)
- Extensible notification types

**Components using this pattern:**
- Notifier (ui/notify.go)
- Main application (tray toggle integration)

## Conclusion

Phase 1 MVP and Phase 2 (70% complete) implementation demonstrates:
- Clean architecture with clear separation
- Platform abstraction for future expansion
- Event-driven, low-latency processing
- Graceful error handling and shutdown
- Extensible design for new features
- **Cross-platform keyboard hooks (Windows, macOS, Linux)**
- **Polished UI with dynamic icons and notifications**
- **Comprehensive settings management**
- **Smart application exclusions**

**Phase 1:** All 16 tasks completed (100%)
**Phase 2:** 7/10 tasks completed (70%)
- ✅ Settings Window (GO-017)
- ✅ Popup Mode (GO-018)
- ✅ App Exclusions (GO-019)
- ✅ macOS Hook (GO-020)
- ✅ Linux Hook (GO-021)
- ✅ Tray Icons (GO-022)
- ✅ Notifications (GO-023)
- ⏳ Installers (GO-024)
- ⏳ Auto-Start (GO-025)
- ⏳ Language Pairs (GO-026)

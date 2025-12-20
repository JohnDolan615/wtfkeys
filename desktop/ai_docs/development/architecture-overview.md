# WTFKey Desktop Architecture Overview

**Version:** 1.0.0-phase2 (Phase 2: 50% Complete)
**Language:** Go 1.25.5
**Primary Platform:** Windows, macOS, Linux (keyboard hooks complete)
**Last Updated:** December 19, 2025

## System Architecture

### High-Level Overview

WTFKey is a background desktop application that monitors keyboard input, detects when users are typing in the wrong keyboard layout, and automatically corrects the text. The architecture follows a modular, event-driven design with clear separation of concerns.

```
┌─────────────────────────────────────────────────────────┐
│                      main.go                             │
│              (Application Orchestration)                 │
└─────────────────────────────────────────────────────────┘
         │        │         │         │         │
         ▼        ▼         ▼         ▼         ▼
    ┌────────┬──────────┬──────────┬──────────┬────────┐
    │ config │ keyboard │ switcher │    ui    │ logger │
    └────────┴──────────┴──────────┴──────────┴────────┘
         │        │         │         │
         │        │         │         │
         ▼        ▼         ▼         ▼
    ┌────────┬──────────┬──────────┬──────────┐
    │  YAML  │  Win32   │Dictionary│  Fyne    │
    │  File  │   API    │  Files   │   v2     │
    └────────┴──────────┴──────────┴──────────┘
```

### Package Structure

```
desktop/
├── main.go                    # Entry point & component integration
├── config/                    # Configuration management
│   ├── config.go             # Config struct definitions
│   ├── defaults.go           # Default configuration
│   ├── load.go               # YAML loading logic
│   └── path.go               # Platform-specific paths
├── keyboard/                  # Low-level keyboard integration
│   ├── hook.go               # Hook interface & event types
│   ├── hook_windows.go       # Windows hook implementation
│   ├── hook_darwin.go        # macOS stub
│   ├── hook_linux.go         # Linux stub
│   ├── hotkey.go             # Hotkey handler interface
│   ├── hotkey_windows.go     # Windows hotkey implementation
│   ├── hotkey_darwin.go      # macOS stub
│   ├── hotkey_linux.go       # Linux stub
│   ├── foreground.go         # Foreground app detector interface
│   ├── foreground_windows.go # Windows active app detection
│   ├── foreground_darwin.go  # macOS stub
│   └── foreground_linux.go   # Linux stub
├── switcher/                  # Core layout detection & replacement
│   ├── detector.go           # Wrong layout detection
│   ├── converter.go          # Layout conversion logic
│   ├── mapping.go            # Character mapping tables
│   ├── replacer.go           # Text replacement interface
│   ├── replacer_windows.go   # Windows SendInput implementation
│   ├── replacer_darwin.go    # macOS stub
│   ├── replacer_linux.go     # Linux stub
│   ├── buffer.go             # Input buffering & word boundaries
│   ├── exclusions.go         # App exclusion checker
│   └── *_test.go             # Unit tests
├── ui/                        # User interface
│   ├── tray.go               # System tray manager (Fyne v2)
│   ├── settings.go           # Settings window
│   ├── popup.go              # Popup confirmation manager
│   ├── cursor.go             # Cursor locator interface
│   ├── cursor_windows.go     # Windows caret position detection
│   ├── cursor_darwin.go      # macOS stub
│   └── cursor_linux.go       # Linux stub
├── dictionary/                # Word validation dictionaries
│   └── words_en.txt          # English word list
└── layouts/                   # (Future: layout definitions)
```

## Core Components

### 1. Configuration System (`config/`)

**Purpose:** Load, validate, and provide application configuration

**Key Types:**
```go
type Config struct {
    Enabled   bool
    Behavior  BehaviorConfig
    Layouts   []LayoutConfig
    Detection DetectionConfig
}
```

**Responsibilities:**
- Load YAML configuration from platform-specific paths
- Provide sensible defaults
- Validate configuration values
- Support runtime configuration updates

**Platform Paths:**
- Windows: `%APPDATA%/wtfkey/config.yaml`
- macOS: `~/Library/Application Support/wtfkey/config.yaml`
- Linux: `~/.config/wtfkey/config.yaml`

**Configuration Flow:**
1. Determine platform-specific config path
2. Attempt to load YAML file
3. On error, fall back to defaults
4. Validate loaded configuration
5. Return Config struct

### 2. Keyboard Hook System (`keyboard/`)

**Purpose:** Capture low-level keyboard events across all applications

**Key Interfaces:**
```go
type Hook interface {
    Start() error
    Stop()
    Events() <-chan KeyEvent
}

type KeyEvent struct {
    KeyCode uint32
    Char    rune
}
```

**Windows Implementation:**
- Uses Win32 `SetWindowsHookEx` with `WH_KEYBOARD_LL`
- Runs message pump in separate goroutine
- Translates Win32 events to KeyEvent structs
- Non-blocking event channel (buffered 100 events)

**macOS Implementation (GO-020 Complete):**
- Uses CGEventTap for global event monitoring
- Requires Accessibility permissions via `AXIsProcessTrusted()`
- CGO with CoreGraphics, CoreFoundation, Carbon, ApplicationServices frameworks
- CFRunLoop in dedicated goroutine for event processing
- `CGEventKeyboardGetUnicodeString()` for character conversion
- Auto re-enable if system disables tap

**Linux Implementation (GO-021 Complete):**
- Uses X11 XRecord extension (no root required)
- Dual X display pattern (control + data connections)
- Wayland detection with clear error messages (requires XWayland)
- `XkbKeycodeToKeysym()` + `XLookupString()` for character conversion
- CGO with libX11 and libXtst

**Event Flow:**
1. Hook installed at OS level
2. User presses key
3. OS invokes hook callback
4. Callback translates to KeyEvent
5. Event sent to channel
6. Main goroutine processes event

### 3. Hotkey Handler (`keyboard/`)

**Purpose:** Register global hotkeys for manual correction trigger

**Key Interfaces:**
```go
type HotkeyHandler interface {
    Register() error
    Unregister() error
}
```

**Windows Implementation:**
- Uses Win32 `RegisterHotKey` API
- Parses hotkey strings (e.g., "Ctrl+Space")
- Runs message pump for hotkey messages
- Triggers callback on hotkey press

**Hotkey String Format:**
- "Ctrl+Space", "Alt+K", "Ctrl+Shift+L"
- Case-insensitive
- Supports Ctrl, Alt, Shift modifiers
- Single character or special keys

**Lifecycle:**
1. Parse hotkey configuration
2. Create handler with callback
3. Register hotkey with OS
4. Wait for hotkey messages
5. Invoke callback on trigger
6. Unregister on shutdown

### 4. Layout Detection & Conversion (`switcher/`)

**Purpose:** Detect wrong layout usage and convert text

**Key Components:**

**Detector:**
- Loads dictionaries for each layout
- Checks if words exist in expected language
- Calculates confidence scores
- Determines which layout was likely used

**Converter:**
- Character-level mapping between layouts
- Bidirectional conversion (e.g., QWERTY ↔ Cyrillic)
- Preserves case and special characters

**Mapping Tables:**
- Hardcoded character mappings
- Example: 'q' (QWERTY) → 'й' (Cyrillic)
- Covers all letters, some punctuation

**Detection Algorithm:**
1. Receive word from buffer
2. Check if word exists in primary dictionary
3. If not found, convert to alternate layouts
4. Check converted word in alternate dictionaries
5. Calculate confidence based on matches
6. Return detected wrong layout and correction

**Confidence Scoring:**
- Character frequency analysis
- Dictionary match percentage
- Configurable threshold (default: 0.6)

### 5. Text Replacement (`switcher/`)

**Purpose:** Delete wrong text and type corrected text

**Key Interface:**
```go
type Replacer interface {
    Replace(length int, text string) error
}
```

**Windows Implementation:**
- Uses Win32 `SendInput` API
- Simulates backspace keypresses (delete wrong text)
- Simulates character keypresses (type corrected text)
- Handles Unicode characters via `KEYEVENTF_UNICODE`

**Replacement Flow:**
1. Calculate deletion count (wrong text length)
2. Generate backspace INPUT structures
3. Generate character INPUT structures
4. Send all inputs via single `SendInput` call
5. OS processes inputs as if user typed them

**Platform Stubs:**
- Return "not implemented" errors
- Allow compilation on macOS/Linux

### 6. Input Buffer (`switcher/`)

**Purpose:** Accumulate characters and detect word boundaries

**Key Features:**
- Character-by-character accumulation
- Word boundary detection (space, punctuation, Enter)
- Backspace handling (character removal)
- Callback invocation on word completion

**Buffer Management:**
```go
type Buffer struct {
    chars    []rune
    onWord   func(string)
}
```

**Word Boundary Logic:**
- Space, Tab, Enter trigger callback
- Punctuation (. , ! ? ; :) triggers callback
- Callback receives completed word
- Buffer clears after callback
- Boundary character appended to replacement

**Example Flow:**
```
User types: "h e l l o <space>"
Buffer:     [h] → [h,e] → [h,e,l] → [h,e,l,l] → [h,e,l,l,o]
Boundary:   Detected on <space>
Callback:   onWord("hello") invoked
Buffer:     Cleared
```

### 7. Foreground App Detection (`keyboard/`)

**Purpose:** Detect which application currently has keyboard focus

**Key Interface:**
```go
type ForegroundDetector interface {
    GetActiveApp() string
}
```

**Windows Implementation:**
- Uses `GetForegroundWindow()` to get active window
- Uses `GetWindowThreadProcessId()` to get process ID
- Uses `OpenProcess()` and `QueryFullProcessImageName()` to get executable path
- Extracts base filename (e.g., "Code.exe", "WindowsTerminal.exe")
- Returns empty string on any error (graceful degradation)

**Platform Stubs (macOS/Linux):**
- Return empty string (no detection)
- Future: macOS NSWorkspace API, Linux /proc or wmctrl

**Performance:**
- O(1) operation, microseconds to execute
- Called once per word boundary (not per keystroke)
- No polling, on-demand only

### 8. Exclusion Checking (`switcher/`)

**Purpose:** Thread-safe case-insensitive application name matching

**Key Type:**
```go
type ExclusionChecker struct {
    apps map[string]struct{}
    mu   sync.RWMutex
}
```

**Responsibilities:**
- Maintain set of excluded application names
- O(1) lookup for exclusion check
- Case-insensitive comparison
- Thread-safe concurrent access
- Runtime updates on config change

**Integration:**
- Initialized with config's ExcludedApps list
- Checked in buffer callback before processing
- Updated when settings change via `Update()` method
- Early return prevents processing in excluded apps

### 9. System Tray UI (`ui/`)

**Purpose:** Provide minimal, persistent user interface

**Key Features:**
- System tray icon (platform-native)
- Menu with enable/disable toggle
- Settings access
- Quit option

**Implementation:**
- Built on Fyne v2 framework
- Uses `fyne.io/fyne/v2/driver/desktop` APIs
- Callback-based integration with main app
- Dynamic menu updates on state changes

**Tray Architecture:**
```go
type TrayManager struct {
    app        fyne.App
    enabled    bool
    onToggle   func(bool)
    onSettings func()
    onQuit     func()
}
```

### 10. Settings Window (`ui/`)

**Purpose:** Comprehensive configuration management UI

**Key Features:**
- 5-tab interface (General, Languages, Behavior, Exclusions, About)
- Live configuration editing
- Save/Cancel buttons
- onChange callback for live reload

**Exclusions Tab:**
- List widget showing excluded apps
- Add/remove functionality
- Pre-populated with sensible defaults (IDEs, terminals)

### 11. Popup Manager (`ui/`)

**Purpose:** Show confirmation dialogs for wrong-layout detections

**Key Features:**
- Shows "original -> corrected" text
- Channel-based result pattern
- Configurable timeout
- Keyboard shortcuts (Enter/Esc)
- Cursor positioning (near text being typed)

**Result Types:**
```go
const (
    PopupConfirmed  // User accepted
    PopupDismissed  // User cancelled
    PopupTimedOut   // Auto-dismissed
)
```

### 12. Application Orchestration (`main.go`)

**Purpose:** Initialize, integrate, and manage all components

**Initialization Sequence:**
1. Load configuration (or use defaults)
2. Create Fyne application
3. Initialize keyboard hook
4. Initialize detector with config
5. Initialize replacer
6. Initialize settings window
7. Initialize popup manager
8. Initialize foreground detector
9. Initialize exclusion checker
10. Create buffer with word callback (includes exclusion check)
11. Setup hotkey handler (if hotkey mode)
12. Setup system tray with callbacks
13. Start keyboard hook
14. Launch event processing goroutine
15. Setup signal handlers
16. Run Fyne app (blocks until quit)
17. Cleanup (deferred)

**Operating Modes:**

**Auto Mode:**
- Buffer callback checks if app is excluded (early return if yes)
- Detector checks every completed word
- Wrong layout triggers automatic replacement
- No hotkey registration needed

**Popup Mode:**
- Buffer callback checks if app is excluded (early return if yes)
- Detector checks every completed word
- Wrong layout shows popup confirmation
- User confirms/dismisses via popup or timeout
- Replacement only on confirmation

**Hotkey Mode:**
- Buffer accumulates characters (no exclusion check)
- No automatic detection
- User presses hotkey to trigger check
- Current buffer word checked and replaced

**Event Processing:**
```go
go func() {
    for event := range hook.Events() {
        if event.KeyCode == 0x08 { // Backspace
            buffer.Backspace()
        } else if event.Char != 0 {
            buffer.Add(event.Char)
        }
    }
}()
```

**Shutdown Sequence:**
1. User quits (tray menu or signal)
2. `app.Quit()` called
3. Fyne event loop exits
4. `main()` continues to deferred statements
5. Keyboard hook stopped
6. Hotkey unregistered
7. Channels closed
8. Process exits

## Data Flow

### Auto Mode Word Correction

```
User types: "ghbdtn" (wrong layout, should be "привет" in Russian)

1. Keyboard Hook
   ├─ Captures 'g' → KeyEvent{Char: 'g'}
   ├─ Captures 'h' → KeyEvent{Char: 'h'}
   ├─ Captures 'b' → KeyEvent{Char: 'b'}
   ├─ ... (more chars)
   └─ Captures ' ' → KeyEvent{Char: ' '}

2. Event Processing Goroutine
   ├─ Receives events from channel
   ├─ Calls buffer.Add('g')
   ├─ Calls buffer.Add('h')
   ├─ ... (more adds)
   └─ Calls buffer.Add(' ') → triggers word boundary

3. Buffer
   ├─ Accumulates: [g,h,b,b,t,y]
   ├─ Detects boundary on space
   ├─ Calls onWord("ghbdtn")
   └─ Clears buffer

4. Word Callback (main.go)
   ├─ Checks cfg.Enabled → true
   ├─ Checks mode → "auto"
   └─ Calls detector.Check("ghbdtn")

5. Detector
   ├─ Checks "ghbdtn" in English dict → not found
   ├─ Converts to Cyrillic → "привет"
   ├─ Checks "привет" in Russian dict → found!
   ├─ Calculates confidence → 1.0
   └─ Returns (true, "привет")

6. Main Callback
   ├─ Receives wrong=true, corrected="привет"
   └─ Calls replacer.Replace(7, "привет ")

7. Replacer
   ├─ Generates 7 backspace inputs
   ├─ Generates inputs for "привет "
   ├─ Calls SendInput with all inputs
   └─ OS types corrected text

8. User sees: "привет " (correct Russian text)
```

### Hotkey Mode Word Correction

```
User types: "ghbdtn" then presses Ctrl+Space

1-3. (Same as Auto Mode, but buffer doesn't trigger callback)

4. Hotkey Handler
   ├─ Detects Ctrl+Space pressed
   └─ Calls hotkey callback

5. Hotkey Callback (main.go)
   ├─ Calls buffer.Current() → "ghbdtn"
   ├─ Calls detector.Check("ghbdtn")
   └─ ... (same detection as auto mode)

6-8. (Same as Auto Mode)
```

## Concurrency Model

### Goroutines

**Main Goroutine:**
- Runs initialization
- Blocks on `app.Run()` (Fyne event loop)
- Handles cleanup after quit

**Event Processing Goroutine:**
- Reads from `hook.Events()` channel
- Processes keyboard events
- Calls buffer methods
- Terminates when channel closes

**Hook Goroutine (Windows):**
- Runs Win32 message pump
- Dispatches hook callbacks
- Sends events to channel
- Terminates on `hook.Stop()`

**Hotkey Goroutine (Windows):**
- Runs Win32 message pump for hotkey
- Dispatches hotkey messages
- Calls registered callback
- Terminates on unregister

**Signal Handler Goroutine:**
- Waits on signal channel
- Triggers quit on SIGINT/SIGTERM
- Allows graceful shutdown

### Synchronization

**Event Channel:**
- Buffered (100 events)
- Producer: Hook goroutine
- Consumer: Event processing goroutine
- Closed on hook stop

**State Sharing:**
- `cfg.Enabled` accessed from multiple goroutines
- Currently no mutex (bool read/write assumed atomic)
- Future: Consider sync.atomic for strict correctness

**Callback Execution:**
- Callbacks invoked in caller's goroutine
- Word callback runs in event processing goroutine
- Tray callbacks run in Fyne event loop goroutine
- Hotkey callback runs in hotkey goroutine

## Platform Abstraction

### Build Tags

**Purpose:** Compile platform-specific code only on target OS

**Files with Build Tags:**
- `//go:build windows` - Windows implementation
- `//go:build darwin` - macOS implementation
- `//go:build linux` - Linux implementation

**Package Patterns:**

Each platform-specific package has:
- Common interface file (no build tag)
- Platform implementations (with build tags)
- Constructor calls platform-specific factory

Example (`keyboard/hook.go`):
```go
// No build tag - common interface
type Hook interface { ... }

// Factory function
func NewHook() (Hook, error) {
    return newPlatformHook()
}
```

Example (`keyboard/hook_windows.go`):
```go
//go:build windows

func newPlatformHook() (Hook, error) {
    // Windows-specific implementation
}
```

### Platform Support Matrix

| Component          | Windows | macOS | Linux |
|--------------------|---------|-------|-------|
| Config             | ✓ Full  | ✓ Full | ✓ Full |
| Detector           | ✓ Full  | ✓ Full | ✓ Full |
| Converter          | ✓ Full  | ✓ Full | ✓ Full |
| Buffer             | ✓ Full  | ✓ Full | ✓ Full |
| Exclusion Checker  | ✓ Full  | ✓ Full | ✓ Full |
| Tray               | ✓ Full  | ✓ Full | ✓ Full |
| Settings Window    | ✓ Full  | ✓ Full | ✓ Full |
| Popup Manager      | ✓ Full  | ✓ Full | ✓ Full |
| Hook               | ✓ Full  | ✓ Full (GO-020) | ✓ Full (GO-021) |
| Hotkey             | ✓ Full  | ⚠ Stub | ⚠ Stub |
| Replacer           | ✓ Full  | ⚠ Stub | ⚠ Stub |
| Foreground Detector| ✓ Full  | ⚠ Stub | ⚠ Stub |
| Cursor Locator     | ✓ Full  | ⚠ Stub | ⚠ Stub |

**Legend:**
- ✓ Full: Complete implementation
- ⚠ Stub: Interface implemented, returns empty/error (graceful degradation)

**Phase 2 Progress (50% Complete):**
- GO-020: macOS keyboard hook (CGEventTap) - COMPLETE
- GO-021: Linux keyboard hook (XRecord) - COMPLETE
- Pending: Text replacement (Replacer) for macOS and Linux

## Dependencies

### Direct Dependencies

```go
require (
    fyne.io/fyne/v2 v2.7.1           // UI framework (tray)
    golang.org/x/sys v0.39.0          // Windows API bindings
    gopkg.in/yaml.v3 v3.0.1           // Config parsing
)
```

### Dependency Rationale

**Fyne v2:**
- Cross-platform UI framework
- System tray support on Windows, macOS, Linux
- No CGO required (pure Go)
- Active development and maintenance
- Future: Settings window, dialogs

**golang.org/x/sys:**
- Official Go extended library
- Safe Windows API bindings
- Type-safe syscall wrappers
- Well-maintained

**gopkg.in/yaml.v3:**
- Standard YAML library for Go
- Human-readable config format
- Comments supported
- Well-tested

### Transitive Dependencies

Fyne brings many dependencies for rendering, windowing, and platform integration. These are managed automatically via `go.mod` and don't require direct interaction.

## Error Handling Strategy

### Configuration Errors
- **Strategy:** Log and fall back to defaults
- **Rationale:** Application should run even if config is missing/invalid
- **Example:** Missing config file → use default English layout

### Hook Initialization Errors
- **Strategy:** Fatal error, exit application
- **Rationale:** App is useless without keyboard hook
- **Example:** Hook already registered → log error and exit

### Hotkey Registration Errors
- **Strategy:** Log error, continue without hotkey
- **Rationale:** Application can run without hotkey (auto mode)
- **Example:** Hotkey already taken → log warning, disable hotkey mode

### Replacement Errors
- **Strategy:** Log error, continue processing
- **Rationale:** One failed replacement shouldn't crash app
- **Example:** SendInput fails → log error, buffer cleared

### Platform Not Implemented
- **Strategy:** Return descriptive error
- **Rationale:** Clear message about platform support
- **Example:** Hook on macOS → "keyboard hook not implemented on macOS"

## Testing Strategy

### Unit Tests

**Current Coverage:**
- `switcher/buffer_test.go` - Buffer word detection
- `switcher/converter_test.go` - Layout conversion
- `switcher/detector_test.go` - Wrong layout detection

**Test Approach:**
- Table-driven tests
- Mock dependencies where needed
- Test edge cases (empty input, special chars)
- Verify state changes

**Example Test:**
```go
func TestBufferWordBoundary(t *testing.T) {
    var capturedWord string
    buf := NewBuffer(func(word string) {
        capturedWord = word
    })

    buf.Add('h')
    buf.Add('e')
    buf.Add('y')
    buf.Add(' ')

    if capturedWord != "hey" {
        t.Errorf("Expected 'hey', got '%s'", capturedWord)
    }
}
```

### Integration Tests

**Not Yet Implemented**

**Future Scope:**
- End-to-end hook → buffer → detector → replacer
- Multi-component interaction tests
- Mock OS APIs for deterministic testing
- Test both auto and hotkey modes

### Manual Testing

**Current Approach:**
1. Build application
2. Run with various configs
3. Type test phrases
4. Verify corrections
5. Test tray interactions
6. Test graceful shutdown

**Test Scenarios:**
- Type wrong layout words with spaces
- Type wrong layout words with punctuation
- Rapid typing
- Backspace corrections
- Toggle enabled/disabled
- Switch modes (auto ↔ hotkey)
- Hotkey trigger
- Quit via tray

## Performance Considerations

### Event Processing
- Buffered channel (100 events) prevents blocking
- Simple character append (O(1) amortized)
- Dictionary lookups use map (O(1) average)

### Memory Usage
- Small dictionaries loaded into memory (MB range)
- Event channel bounded (100 events * ~16 bytes = 1.6KB)
- Buffer typically < 100 chars (< 400 bytes)
- Minimal allocations in hot path

### CPU Usage
- Idle when no typing (event-driven)
- Hook callback very fast (microseconds)
- Detection only on word boundaries (not every char)
- Replacement single syscall (batched inputs)

### Optimization Opportunities
1. **Dictionary Loading:** Lazy load or use trie for space
2. **Event Processing:** Batch processing if needed
3. **Confidence Calculation:** Cache results for repeated words
4. **Buffer Allocation:** Pre-allocate buffer capacity

## Security Considerations

### Keyboard Hook Risks
- **Risk:** Keylogger-like behavior
- **Mitigation:** No logging of key content, open-source code
- **Note:** Users should trust the application

### Privilege Requirements
- **Windows:** No admin required for `WH_KEYBOARD_LL`
- **Future macOS:** Accessibility permissions needed
- **Future Linux:** Depends on implementation (X11 vs Wayland)

### Input Injection
- **Method:** Win32 `SendInput` simulates keyboard
- **Risk:** Could be used maliciously
- **Mitigation:** Only replaces detected wrong layout words

### Configuration
- **Storage:** Plain text YAML in user directory
- **Risk:** Readable by other user processes
- **Future:** Consider encrypted settings if needed

## Extensibility

### Adding New Layouts

1. Create character mapping in `switcher/mapping.go`
2. Add dictionary file in `dictionary/`
3. Update default config with new layout
4. Update detector to support new layout pair

**Example:**
```go
// Hebrew layout mapping
var hebrewMap = map[rune]rune{
    'q': 'ק', 'w': 'ר', 'e': 'א', // ...
}
```

### Adding New Platforms

1. Implement Hook interface in `keyboard/hook_<platform>.go`
2. Implement HotkeyHandler in `keyboard/hotkey_<platform>.go`
3. Implement Replacer in `switcher/replacer_<platform>.go`
4. Add platform-specific config path in `config/path.go`
5. Test with existing main application logic

**Approaches:**
- **macOS:** CoreGraphics event taps, Accessibility APIs
- **Linux:** X11 XRecord, evdev, or Wayland protocols

### Adding Features

**Settings UI:**
- Create Fyne window in `ui/settings.go`
- Implement form for config editing
- Save changes to YAML
- Reload config in main application

**Statistics:**
- Add counter fields to config or separate state
- Increment on replacements
- Persist to file or memory only
- Display in tray menu or settings window

**Auto-Updates:**
- Version checking via HTTP request
- Download new binary
- Replace executable and restart
- Platform-specific installation

## Deployment

### Build Process

**Windows:**
```bash
go build -o desktop.exe
```

**macOS:**
```bash
go build -o desktop
```

**Linux:**
```bash
go build -o desktop
```

### Distribution

**Current:** Manual binary distribution

**Future:**
- Windows: Installer (NSIS, WiX)
- macOS: .app bundle, DMG
- Linux: .deb, .rpm, AppImage

### Auto-Start

**Windows:**
- Registry: `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
- Shortcut in Startup folder

**macOS:**
- Launch Agent plist in `~/Library/LaunchAgents/`

**Linux:**
- Desktop file in `~/.config/autostart/`

### Update Mechanism

**Not Yet Implemented**

**Future Approach:**
1. Check for updates on startup
2. Download new version if available
3. Verify signature
4. Replace binary
5. Restart application

## Debugging & Logging

### Current Logging

**Approach:** Standard `log` package to stdout/stderr

**Log Events:**
- Application start with version
- Config loading (success/error)
- Component initialization
- Hook start/stop
- Hotkey registration
- State changes (enabled/disabled)
- Replacement errors
- Shutdown events

**Example Output:**
```
2025/12/19 15:05:00 WTFKey 1.0.0-mvp starting...
2025/12/19 15:05:00 Keyboard hook started
2025/12/19 15:05:00 Hotkey registered: Ctrl+Space
2025/12/19 15:05:00 WTFKey 1.0.0-mvp ready (mode: auto)
2025/12/19 15:10:30 WTFKey disabled
2025/12/19 15:15:00 Shutdown signal received
2025/12/19 15:15:00 Keyboard hook stopped
```

### Future Logging Enhancements

**Structured Logging:**
- Use `slog` (Go 1.21+) for structured logs
- JSON output for log aggregation
- Configurable log levels (debug, info, warn, error)

**Log Rotation:**
- Write logs to file (configurable)
- Rotate on size or date
- Compress old logs

**Diagnostic Mode:**
- Enable verbose logging for debugging
- Log every keypress (with user consent)
- Trace detector decisions

### Debugging Tools

**Current:**
- Standard Go debugger (Delve)
- Print statements
- Manual testing

**Future:**
- Remote debugging support
- Performance profiling (pprof)
- Memory profiling
- Crash reporting (Sentry, etc.)

## Future Architecture Considerations

### Multi-Layout Support
- Detect among 3+ layouts simultaneously
- User configurable layout priorities
- Auto-detection of active layouts

### Machine Learning
- Train ML model on user's typing patterns
- Improve detection accuracy
- Adapt to user's vocabulary

### Cloud Sync
- Sync configuration across devices
- Share custom dictionaries
- Backup correction history

### Plugin System
- User-defined correction rules
- Custom layout mappings
- Integration with other tools

### Performance Monitoring
- Track correction accuracy
- Measure latency (keypress → replacement)
- Optimize based on metrics

## Conclusion

WTFKey's architecture is designed for:
- **Modularity:** Clear package boundaries
- **Extensibility:** Easy to add layouts, platforms, features
- **Maintainability:** Simple, readable code
- **Testability:** Unit tests for core logic
- **Performance:** Event-driven, minimal overhead
- **Cross-platform:** Build tags and abstraction layers

The Phase 1 MVP provides a solid foundation for future enhancements while delivering immediate value to Windows users who frequently switch between keyboard layouts.

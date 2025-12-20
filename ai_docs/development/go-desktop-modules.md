# WTFKey Desktop - Module Reference

**Version:** 1.0
**Last Updated:** 2025-12-19
**Status:** Initial Setup Complete

---

## Overview

This document provides a detailed reference for all Go packages/modules in the WTFKey desktop application. Each module is described with its purpose, current status, planned functionality, and dependencies.

---

## Module Index

1. [Main Package](#main-package)
2. [Config Module](#config-module)
3. [Keyboard Module](#keyboard-module)
4. [Switcher Module](#switcher-module)
5. [Dictionary Module](#dictionary-module)
6. [UI Module](#ui-module)
7. [Assets Directory](#assets-directory)
8. [Layouts Directory](#layouts-directory)

---

## Main Package

**Path:** `desktop/main.go`
**Status:** ✅ Implemented (Basic)
**Task:** GO-001

### Purpose

Application entry point that coordinates all modules and manages the application lifecycle.

### Current Implementation

```go
package main

import "fmt"

var version = "dev"

func main() {
	fmt.Printf("WTFKey %s\n", version)
}
```

### Planned Functionality

- Initialize configuration system
- Start platform-specific keyboard hook
- Load dictionaries into memory
- Initialize system tray UI
- Handle graceful shutdown
- Coordinate component lifecycle

### Future Structure

```go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"
    "syscall"

    "github.com/johndolan615/wtfkey/desktop/config"
    "github.com/johndolan615/wtfkey/desktop/keyboard"
    "github.com/johndolan615/wtfkey/desktop/switcher"
    "github.com/johndolan615/wtfkey/desktop/ui"
)

var version = "dev"

func main() {
    // Load configuration
    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    // Initialize components
    dict := dictionary.New(cfg)
    hook := keyboard.NewHook()
    sw := switcher.New(cfg, dict)
    tray := ui.NewTray(cfg, sw)

    // Setup graceful shutdown
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

    // Start application
    if err := hook.Start(ctx, sw.HandleInput); err != nil {
        log.Fatalf("Failed to start keyboard hook: %v", err)
    }

    tray.Run()

    // Wait for shutdown
    <-sigChan
    log.Println("Shutting down...")
}
```

### Dependencies

- All other modules (config, keyboard, switcher, dictionary, ui)
- Standard library: `context`, `log`, `os`, `os/signal`, `syscall`

---

## Config Module

**Path:** `desktop/config/`
**Status:** ✅ Core Complete
**Tasks:** GO-002 ✅, GO-003 ✅, GO-004 ✅

### Purpose

Manage application configuration including loading, saving, validation, and providing default values.

### Current Files

```
config/
├── config.go          # ✅ Main config struct definitions (GO-002)
├── defaults.go        # ✅ Default configuration values (GO-002)
├── path.go            # ✅ Platform-specific config paths (GO-003)
└── load.go            # ✅ YAML loading/saving (GO-004)
```

### Configuration Schema (Implemented)

```go
package config

// Config represents the root configuration structure for WTFKey
type Config struct {
    Version      int          `yaml:"version"`
    Enabled      bool         `yaml:"enabled"`
    Languages    Languages    `yaml:"languages"`
    Behavior     Behavior     `yaml:"behavior"`
    Detection    Detection    `yaml:"detection"`
    ExcludedApps []string     `yaml:"excluded_apps"`
    UI           UIConfig     `yaml:"ui"`
}

// Languages defines the language pairs for keyboard layout switching
type Languages struct {
    Primary    string   `yaml:"primary"`
    Secondary  string   `yaml:"secondary"`
    Additional []string `yaml:"additional_pairs"`
}

// Behavior controls how WTFKey responds to wrong-layout detection
type Behavior struct {
    Mode           string `yaml:"mode"` // popup | hotkey | auto
    PopupTimeoutMs int    `yaml:"popup_timeout_ms"`
    Hotkey         string `yaml:"hotkey"`
}

// Detection configures the wrong-layout detection algorithm
type Detection struct {
    MinWordLength int  `yaml:"min_word_length"`
    UseDictionary bool `yaml:"use_dictionary"`
}

// UIConfig controls the user interface behavior
type UIConfig struct {
    StartMinimized    bool `yaml:"start_minimized"`
    ShowNotifications bool `yaml:"show_notifications"`
}
```

### Default Configuration (Implemented)

The `Default()` function returns a Config with the following values:

```go
func Default() Config {
    return Config{
        Version: 1,
        Enabled: true,
        Languages: Languages{
            Primary:    "ru",
            Secondary:  "en",
            Additional: []string{},
        },
        Behavior: Behavior{
            Mode:           "popup",
            PopupTimeoutMs: 3000,
            Hotkey:         "Ctrl+Shift+S",
        },
        Detection: Detection{
            MinWordLength: 3,
            UseDictionary: true,
        },
        ExcludedApps: []string{
            "Code.exe",
            "idea64.exe",
            "Terminal.app",
        },
        UI: UIConfig{
            StartMinimized:    true,
            ShowNotifications: true,
        },
    }
}
```

### Key Functions

#### Implemented (GO-002)

```go
// Default returns a Config with sensible default values
func Default() Config
```

#### Implemented (GO-003)

```go
// Path returns the full path to config.yaml based on the current OS
func Path() string

// Dir returns the config directory path
func Dir() string
```

#### Implemented (GO-004)

```go
// Load loads configuration from default platform location
// Returns default config if file doesn't exist
func Load() (*Config, error)

// Save saves configuration to default location
// Creates parent directories if needed
func (c *Config) Save() error
```

#### Planned (Future)

```go
// LoadFrom loads configuration from specific path
func LoadFrom(path string) (*Config, error)

// SaveTo saves configuration to specific path
func (c *Config) SaveTo(path string) error

// Validate checks configuration validity
func (c *Config) Validate() error
```

### Platform-Specific Paths (Implemented)

The `Path()` function in `path.go` returns OS-specific configuration file paths:

**Windows:** `%APPDATA%\WTFKey\config.yaml`
**macOS:** `~/Library/Application Support/WTFKey/config.yaml`
**Linux:** `~/.config/wtfkey/config.yaml`

```go
// path.go
package config

import (
    "os"
    "path/filepath"
    "runtime"
)

func Path() string {
    switch runtime.GOOS {
    case "windows":
        return filepath.Join(os.Getenv("APPDATA"), "WTFKey", "config.yaml")
    case "darwin":
        home, _ := os.UserHomeDir()
        return filepath.Join(home, "Library", "Application Support", "WTFKey", "config.yaml")
    default: // linux
        home, _ := os.UserHomeDir()
        return filepath.Join(home, ".config", "wtfkey", "config.yaml")
    }
}

func Dir() string {
    return filepath.Dir(Path())
}
```

### Actual Implementation (load.go)

The `load.go` file provides two key functions for config persistence:

```go
// Load reads the configuration from the YAML file.
// Returns the default configuration if the file doesn't exist.
func Load() (*Config, error) {
    data, err := os.ReadFile(Path())
    if err != nil {
        if os.IsNotExist(err) {
            cfg := Default()
            return &cfg, nil
        }
        return nil, err
    }

    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }
    return &cfg, nil
}

// Save writes the configuration to the YAML file.
// Creates parent directories if they don't exist.
func (c *Config) Save() error {
    data, err := yaml.Marshal(c)
    if err != nil {
        return err
    }

    dir := filepath.Dir(Path())
    if err := os.MkdirAll(dir, 0755); err != nil {
        return err
    }

    return os.WriteFile(Path(), data, 0644)
}
```

### Dependencies

- **External:** `gopkg.in/yaml.v3 v3.0.1` (YAML parsing)
- **Standard:** `os`, `path/filepath`

### Related Tasks

- GO-002: Define configuration schema
- GO-003: Implement platform-specific config paths
- GO-004: Implement YAML loading and saving

---

## Keyboard Module

**Path:** `desktop/keyboard/`
**Status:** 🔄 In Progress (Windows Complete)
**Tasks:** GO-010 ✅, GO-011 ✅, GO-014 ✅, GO-020, GO-021

### Purpose

Capture keyboard input system-wide using platform-specific APIs, maintain input buffers, and filter by application context.

### Current Files

```
keyboard/
├── hook.go           # ✅ Common interface definition (GO-010)
├── hook_windows.go   # ✅ Windows implementation (GO-011)
├── hook_darwin.go    # 🔄 macOS implementation (GO-020)
├── hook_linux.go     # 🔄 Linux implementation (GO-021)
├── hotkey.go         # ✅ Hotkey interface and parser (GO-014)
├── hotkey_windows.go # ✅ Windows RegisterHotKey implementation (GO-014)
├── hotkey_darwin.go  # 🔄 macOS stub (GO-014)
├── hotkey_linux.go   # 🔄 Linux stub (GO-014)
└── appfilter.go      # 🔄 Application exclusion filtering
```

### Interface Definition (Implemented - GO-010)

```go
// hook.go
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

### Platform Implementations

#### Windows (Implemented - GO-011)

```go
//go:build windows

package keyboard

import (
    "sync"
    "syscall"
    "time"
    "unsafe"

    "golang.org/x/sys/windows"
)

type windowsHook struct {
    hookHandle uintptr
    events     chan KeyEvent
    stop       chan struct{}
    mu         sync.Mutex
    running    bool
}

func newPlatformHook() (Hook, error) {
    return &windowsHook{
        events: make(chan KeyEvent, 100),
        stop:   make(chan struct{}),
    }, nil
}

func (h *windowsHook) Start() error {
    // Use SetWindowsHookExW with WH_KEYBOARD_LL
    // Install low-level keyboard hook
    // Start Windows message loop
    // Process keyboard events asynchronously
}

func (h *windowsHook) Stop() {
    // Unhook via UnhookWindowsHookEx
    // Clean up channels and message loop
}

func (h *windowsHook) Events() <-chan KeyEvent {
    return h.events
}
```

**Implementation Details:**
- Uses `SetWindowsHookExW` with `WH_KEYBOARD_LL` for low-level keyboard capture
- Windows message loop with `GetMessageW`, `TranslateMessage`, `DispatchMessageW`
- `GetKeyState` for modifier key detection (Shift, Ctrl, Alt)
- `ToUnicode` for virtual key to character conversion
- Non-blocking event channel with 100-event buffer
- Thread-safe Start/Stop with mutex protection
- Proper cleanup via `UnhookWindowsHookEx`

**Windows API Functions Used:**
- `SetWindowsHookExW` - Install keyboard hook
- `UnhookWindowsHookEx` - Remove keyboard hook
- `CallNextHookEx` - Pass event to next hook in chain
- `GetMessageW` - Message pump
- `TranslateMessage` / `DispatchMessageW` - Message processing
- `GetKeyState` - Check modifier keys
- `GetKeyboardState` / `ToUnicode` - Convert keycode to character

**Dependencies:** `golang.org/x/sys v0.39.0`

#### macOS (hook_darwin.go)

```go
//go:build darwin

package keyboard

/*
#cgo LDFLAGS: -framework CoreGraphics -framework ApplicationServices
#include <ApplicationServices/ApplicationServices.h>
*/
import "C"

type darwinHook struct {
    eventTap  C.CFMachPortRef
    runLoop   C.CFRunLoopRef
    handler   InputHandler
    running   bool
}

func NewHook() Hook {
    return &darwinHook{}
}

func (h *darwinHook) Start(ctx context.Context, handler InputHandler) error {
    // Use CGEventTapCreate
    // Request kCGEventKeyDown and kCGEventKeyUp
    // Requires Accessibility permission
}
```

**API Used:** `CGEventTapCreate`, `kCGEventKeyDown`, `kCGEventKeyUp`

#### Linux (hook_linux.go)

```go
//go:build linux

package keyboard

/*
#cgo LDFLAGS: -lX11 -lXtst
#include <X11/Xlib.h>
#include <X11/extensions/record.h>
*/
import "C"

type linuxHook struct {
    display   *C.Display
    context   C.XRecordContext
    handler   InputHandler
    running   bool
}

func NewHook() Hook {
    return &linuxHook{}
}

func (h *linuxHook) Start(ctx context.Context, handler InputHandler) error {
    // Use X11 XRecord extension
    // Listen for KeyPress and KeyRelease events
}
```

**API Used:** `XRecordEnableContext`, `XRecordCreateContext`

### Hotkey Handler (Implemented - GO-014)

```go
// hotkey.go
package keyboard

// Modifier constants for hotkey combinations
const (
    MOD_ALT     = 0x0001
    MOD_CONTROL = 0x0002
    MOD_SHIFT   = 0x0004
    MOD_WIN     = 0x0008
)

type HotkeyHandler interface {
    Register() error
    Unregister() error
    Wait()
}

func NewHotkeyHandler(hotkey string, callback func()) (HotkeyHandler, error)

// ParseHotkey parses a hotkey string like "Ctrl+Shift+S" into modifiers and virtual key code
func ParseHotkey(s string) (modifiers uint, vk uint)
```

**Windows Implementation (hotkey_windows.go):**
```go
//go:build windows

package keyboard

import (
    "sync"
    "syscall"
    "golang.org/x/sys/windows"
)

type windowsHotkeyHandler struct {
    hotkey   string
    callback func()
    hwnd     syscall.Handle
    mu       sync.Mutex
    running  bool
}

func (h *windowsHotkeyHandler) Register() error {
    // Parse hotkey string
    modifiers, vk := ParseHotkey(h.hotkey)

    // Register hotkey with Windows
    // RegisterHotKey(hwnd, id, modifiers, vk)

    // Start message loop to listen for WM_HOTKEY
}

func (h *windowsHotkeyHandler) Wait() {
    // Poll for WM_HOTKEY messages using PeekMessageW
}
```

**Windows API Functions Used:**
- `RegisterHotKey` - Registers a system-wide hotkey
- `UnregisterHotKey` - Removes hotkey registration
- `PeekMessageW` - Non-blocking message polling for WM_HOTKEY (0x0312)
- `TranslateMessage` / `DispatchMessageW` - Message processing

**Features:**
- System-wide hotkey works in any application
- Configurable hotkey string (e.g., "Ctrl+Shift+S", "Alt+Z")
- Non-blocking message polling (50ms sleep)
- Thread-safe registration with mutex protection
- Callback runs in goroutine for async handling

### Input Buffer Management (Moved to Switcher Module)

Note: Input buffer functionality was implemented in the Switcher module as `buffer.go` (GO-013) since it's more closely related to text detection and replacement logic.

### Application Filtering

```go
// buffer.go
package keyboard

type InputBuffer struct {
    chars      []rune
    maxLength  int
    wordBreaks map[rune]bool
}

func NewBuffer(maxLength int) *InputBuffer

func (b *InputBuffer) Add(ch rune)

func (b *InputBuffer) GetWord() string

func (b *InputBuffer) Clear()

func (b *InputBuffer) IsWordBoundary(ch rune) bool
```

### Application Filtering

```go
// appfilter.go
package keyboard

type AppFilter struct {
    excludedApps map[string]bool
}

func NewAppFilter(excluded []string) *AppFilter

func (f *AppFilter) ShouldIgnore(appName string) bool

func (f *AppFilter) AddExclusion(appName string)

func (f *AppFilter) RemoveExclusion(appName string)
```

### Dependencies

- **External:** `golang.org/x/sys v0.39.0` (Windows implementation)
- **Windows:** `syscall`, `unsafe`, `sync`, Windows DLLs (user32.dll)
- **macOS:** CoreGraphics, ApplicationServices frameworks (planned)
- **Linux:** X11 libraries (`libX11`, `libXtst`) (planned)
- **Standard:** `time`, `sync`

### Related Tasks

- GO-010: Define keyboard hook interface - ✅ COMPLETED
- GO-011: Implement Windows keyboard hook - ✅ COMPLETED
- GO-014: Implement hotkey handler - ✅ COMPLETED
- GO-020: Implement macOS keyboard hook - 🔄 PENDING
- GO-021: Implement Linux keyboard hook - 🔄 PENDING

---

## Switcher Module

**Path:** `desktop/switcher/`
**Status:** ✅ Complete
**Tasks:** GO-005 ✅, GO-006 ✅, GO-009 ✅, GO-012 ✅, GO-013 ✅

### Purpose

Detect when text is typed in the wrong layout, convert text between layouts, and coordinate replacement operations.

### Current Files

```
switcher/
├── mapping.go           # ✅ Keyboard layout mappings RU↔EN (GO-005)
├── converter.go         # ✅ Layout-to-layout text conversion (GO-006)
├── converter_test.go    # ✅ Unit tests for converter (GO-006)
├── detector.go          # ✅ Wrong layout detection logic (GO-009)
├── detector_test.go     # ✅ Unit tests for detector (GO-009)
├── replacer.go          # ✅ Text replacer interface (GO-012)
├── replacer_windows.go  # ✅ Windows SendInput implementation (GO-012)
├── replacer_darwin.go   # ✅ macOS stub (GO-012)
├── replacer_linux.go    # ✅ Linux stub (GO-012)
├── buffer.go            # ✅ Input buffer with word detection (GO-013)
└── buffer_test.go       # ✅ Unit tests for buffer (GO-013)
```

### Keyboard Mapping (Implemented - GO-005)

```go
// mapping.go
package switcher

// ruToEn maps Russian keyboard characters to English QWERTY equivalents
var ruToEn = map[rune]rune{
    // lowercase (33 characters)
    'й': 'q', 'ц': 'w', 'у': 'e', 'к': 'r', 'е': 't',
    'н': 'y', 'г': 'u', 'ш': 'i', 'щ': 'o', 'з': 'p',
    'х': '[', 'ъ': ']', 'ф': 'a', 'ы': 's', 'в': 'd',
    'а': 'f', 'п': 'g', 'р': 'h', 'о': 'j', 'л': 'k',
    'д': 'l', 'ж': ';', 'э': '\'', 'я': 'z', 'ч': 'x',
    'с': 'c', 'м': 'v', 'и': 'b', 'т': 'n', 'ь': 'm',
    'б': ',', 'ю': '.', 'ё': '`',
    // uppercase (33 characters)
    'Й': 'Q', 'Ц': 'W', 'У': 'E', 'К': 'R', 'Е': 'T',
    'Н': 'Y', 'Г': 'U', 'Ш': 'I', 'Щ': 'O', 'З': 'P',
    'Х': '{', 'Ъ': '}', 'Ф': 'A', 'Ы': 'S', 'В': 'D',
    'А': 'F', 'П': 'G', 'Р': 'H', 'О': 'J', 'Л': 'K',
    'Д': 'L', 'Ж': ':', 'Э': '"', 'Я': 'Z', 'Ч': 'X',
    'С': 'C', 'М': 'V', 'И': 'B', 'Т': 'N', 'Ь': 'M',
    'Б': '<', 'Ю': '>', 'Ё': '~',
}

// enToRu is auto-generated by inverting ruToEn in init()
var enToRu = make(map[rune]rune)

func init() {
    for ru, en := range ruToEn {
        enToRu[en] = ru
    }
}
```

**Key Details:**
- 66 total character mappings (33 lowercase + 33 uppercase)
- Bidirectional support via auto-generated inverse map
- Covers all Russian ЙЦУКЕН keyboard layout characters

### Converter (Implemented - GO-006)

```go
// converter.go
package switcher

import "strings"

type Converter struct{}

func NewConverter() *Converter {
    return &Converter{}
}

// Convert converts text between keyboard layouts
func (c *Converter) Convert(text string, from, to string) string {
    m := c.getMap(from, to)
    if m == nil {
        return text
    }

    var result strings.Builder
    for _, r := range text {
        if mapped, ok := m[r]; ok {
            result.WriteRune(mapped)
        } else {
            result.WriteRune(r) // Preserve unmapped characters
        }
    }
    return result.String()
}

// EnToRu is a convenience wrapper for English to Russian conversion
func (c *Converter) EnToRu(text string) string {
    return c.Convert(text, "en", "ru")
}

// RuToEn is a convenience wrapper for Russian to English conversion
func (c *Converter) RuToEn(text string) string {
    return c.Convert(text, "ru", "en")
}

func (c *Converter) getMap(from, to string) map[rune]rune {
    if from == "en" && to == "ru" {
        return enToRu
    }
    if from == "ru" && to == "en" {
        return ruToEn
    }
    return nil
}
```

**Test Coverage:**
```go
// converter_test.go
TestConverter validates:
- "ghbdtn" (EN) → "привет" (RU)
- "привет" (RU) → "ghbdtn" (EN)
- "hello" (EN) → "руддщ" (RU)
- "123" preserves numbers in both directions
```

**Status:** All tests passing (4/4)

### Detector (Implemented - GO-009)

```go
// detector.go
package switcher

import (
    "github.com/johndolan615/wtfkey/desktop/config"
    "github.com/johndolan615/wtfkey/desktop/dictionary"
    "unicode"
)

type Detector struct {
    cfg       *config.Config
    converter *Converter
    dictRu    *dictionary.Dictionary
    dictEn    *dictionary.Dictionary
}

func NewDetector(cfg *config.Config) (*Detector, error) {
    dictRu, err := dictionary.Load("ru")
    if err != nil {
        return nil, err
    }

    dictEn, err := dictionary.Load("en")
    if err != nil {
        return nil, err
    }

    return &Detector{
        cfg:       cfg,
        converter: NewConverter(),
        dictRu:    dictRu,
        dictEn:    dictEn,
    }, nil
}

// Check detects if text is typed in wrong layout and returns corrected version
func (d *Detector) Check(text string) (wrong bool, corrected string) {
    if len(text) < d.cfg.Detection.MinWordLength {
        return false, ""
    }

    script := detectScript(text)

    // Try EN→RU conversion for Latin text
    if script == "latin" {
        converted := d.converter.EnToRu(text)
        if d.dictRu.Contains(converted) && !d.dictEn.Contains(text) {
            return true, converted
        }
    }

    // Try RU→EN conversion for Cyrillic text
    if script == "cyrillic" {
        converted := d.converter.RuToEn(text)
        if d.dictEn.Contains(converted) && !d.dictRu.Contains(text) {
            return true, converted
        }
    }

    return false, ""
}

// detectScript identifies the script (Latin, Cyrillic, or Mixed) of the text
func detectScript(text string) string {
    hasLatin := false
    hasCyrillic := false

    for _, r := range text {
        if unicode.In(r, unicode.Latin) {
            hasLatin = true
        }
        if unicode.In(r, unicode.Cyrillic) {
            hasCyrillic = true
        }
    }

    if hasLatin && hasCyrillic {
        return "mixed"
    }
    if hasLatin {
        return "latin"
    }
    if hasCyrillic {
        return "cyrillic"
    }
    return "unknown"
}
```

**Algorithm:**
1. Check if input length >= MinWordLength (from config)
2. Detect script type (Latin vs Cyrillic) to avoid false positives
3. For Latin text: Try EN→RU conversion, verify converted is in RU dict and original NOT in EN dict
4. For Cyrillic text: Try RU→EN conversion, verify converted is in EN dict and original NOT in RU dict
5. Return detection result with corrected text

**Test Coverage (5/5 passing):**
- "ghbdtn" (Latin) → detected as wrong, corrected to "привет"
- "привет" (Cyrillic) → NOT detected as wrong (valid Russian word)
- "hello" (Latin) → NOT detected as wrong (valid English word)
- "ab" (too short) → NOT detected (below MinWordLength threshold)
- "руддщ" (Cyrillic) → detected as wrong, corrected to "hello"

### Replacer (Implemented - GO-012)

```go
// replacer.go
package switcher

type Replacer interface {
    Replace(oldLen int, newText string) error
}

func NewReplacer() (Replacer, error)
```

**Windows Implementation (replacer_windows.go):**
```go
//go:build windows

package switcher

import (
    "syscall"
    "unsafe"
    "golang.org/x/sys/windows"
)

type windowsReplacer struct{}

func (r *windowsReplacer) Replace(oldLen int, newText string) error {
    // 1. Send backspace keystrokes to delete original text
    for i := 0; i < oldLen; i++ {
        sendBackspace()
    }

    // 2. Type replacement text using Unicode input
    for _, ch := range newText {
        sendUnicodeChar(ch)
    }

    return nil
}

func sendBackspace() {
    // Send VK_BACK using SendInput
}

func sendUnicodeChar(ch rune) {
    // Send Unicode character using KEYEVENTF_UNICODE
}
```

**Windows API Functions Used:**
- `SendInput` - Sends keyboard input events
- INPUT structure with `INPUT_KEYBOARD` type
- `KEYEVENTF_UNICODE` (0x0004) for Unicode character input
- `VK_BACK` (0x08) for backspace key

**Algorithm:**
1. Send N backspace keystrokes to delete original text
2. Send each character of replacement text using Unicode input
3. All input sent via `SendInput` for reliability

**Features:**
- Supports all Unicode characters (Cyrillic, emoji, etc.)
- Works in any application
- Reliable text replacement using OS input simulation
- Platform-specific stub implementations for macOS and Linux

### Input Buffer (Implemented - GO-013)

```go
// buffer.go
package switcher

import (
    "sync"
)

type Buffer struct {
    mu      sync.Mutex
    chars   []rune
    onWord  func(word string)
}

func NewBuffer(onWord func(string)) *Buffer {
    return &Buffer{
        chars:  make([]rune, 0, 64),
        onWord: onWord,
    }
}

func (b *Buffer) Add(r rune) {
    b.mu.Lock()
    defer b.mu.Unlock()

    if b.isWordBoundary(r) {
        if len(b.chars) > 0 {
            word := string(b.chars)
            b.chars = b.chars[:0]
            if b.onWord != nil {
                go b.onWord(word) // Run callback in goroutine
            }
        }
        return
    }

    b.chars = append(b.chars, r)
}

func (b *Buffer) Backspace() {
    b.mu.Lock()
    defer b.mu.Unlock()

    if len(b.chars) > 0 {
        b.chars = b.chars[:len(b.chars)-1]
    }
}

func (b *Buffer) Clear() {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.chars = b.chars[:0]
}

func (b *Buffer) Current() string {
    b.mu.Lock()
    defer b.mu.Unlock()
    return string(b.chars)
}

func (b *Buffer) Len() int {
    b.mu.Lock()
    defer b.mu.Unlock()
    return len(b.chars)
}

func (b *Buffer) isWordBoundary(r rune) bool {
    // Detects: space, tab, newline, punctuation, brackets
    return unicode.IsSpace(r) ||
           r == '.' || r == ',' || r == '!' || r == '?' ||
           r == ';' || r == ':' || r == '(' || r == ')' ||
           r == '[' || r == ']' || r == '{' || r == '}' ||
           r == '<' || r == '>'
}
```

**Features:**
- Thread-safe with `sync.Mutex` protection
- Word boundary detection for: space, tab, newline, punctuation, brackets
- Callback runs in goroutine to avoid blocking key events
- Pre-allocated buffer capacity (64 runes) for efficiency
- Zero-copy buffer clearing using slice reset

**Test Coverage (5/5 passing):**
- Basic word detection on space
- Multiple words in sequence
- Backspace handling
- Punctuation as word boundary
- Concurrent access safety

**Usage Example:**
```go
detector := NewDetector(cfg)

buffer := NewBuffer(func(word string) {
    if wrong, corrected := detector.Check(word); wrong {
        replacer.Replace(len(word), corrected)
    }
})

// In event loop:
for event := range hook.Events() {
    if event.KeyCode == VK_BACKSPACE {
        buffer.Backspace()
    } else {
        buffer.Add(event.Char)
    }
}
```

### Dependencies

- **Internal:** `dictionary`, `keyboard` (for replacement)
- **External:** Layout mapping files (YAML)
- **Standard:** `strings`, `unicode`

### Related Tasks

- GO-005: Create keyboard layout mappings - ✅ COMPLETED
- GO-006: Implement layout converter - ✅ COMPLETED
- GO-009: Implement wrong layout detector - ✅ COMPLETED
- GO-012: Implement text replacer - ✅ COMPLETED
- GO-013: Implement input buffer - ✅ COMPLETED

---

## Dictionary Module

**Path:** `desktop/dictionary/`
**Status:** ✅ Complete
**Tasks:** GO-007 ✅, GO-008 ✅

### Purpose

Load word dictionaries from files and provide fast word lookup for layout detection.

### Current Files

```
dictionary/
├── loader.go                           # ✅ Dictionary loading with go:embed (GO-008)
└── assets/
    └── dictionaries/
        ├── ru_common.txt              # ✅ 10,000 Russian words (GO-007)
        └── en_common.txt              # ✅ 10,000 English words (GO-007)
```

### Dictionary Structure (Implemented)

```go
// loader.go
package dictionary

import (
    "bufio"
    "embed"
    "strings"
)

//go:embed assets/dictionaries/*.txt
var dictFS embed.FS

type Dictionary struct {
    words map[string]bool
    lang  string
}

// Load reads a dictionary file and returns a Dictionary instance
func Load(lang string) (*Dictionary, error) {
    path := "assets/dictionaries/" + lang + "_common.txt"
    file, err := dictFS.Open(path)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    d := &Dictionary{
        words: make(map[string]bool),
        lang:  lang,
    }

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        word := strings.ToLower(strings.TrimSpace(scanner.Text()))
        if word != "" && !strings.HasPrefix(word, "#") {
            d.words[word] = true
        }
    }

    return d, scanner.Err()
}

// Contains checks if a word exists in the dictionary (case-insensitive)
func (d *Dictionary) Contains(word string) bool {
    return d.words[strings.ToLower(word)]
}

// Size returns the number of words in the dictionary
func (d *Dictionary) Size() int {
    return len(d.words)
}
```

### Dictionary File Format (Implemented)

**Location:** `desktop/dictionary/assets/dictionaries/`

**Files:**
- `ru_common.txt` - 10,000 most common Russian words (GO-007)
- `en_common.txt` - 10,000 most common English words (GO-007)

**Source:**
- Russian: https://github.com/hingston/russian (10000-russian-words-cyrillic-only.txt)
- English: https://github.com/first20hours/google-10000-english (google-10000-english.txt)

**Format:** Plain text, one word per line, UTF-8 encoded

```
hello
world
keyboard
layout
switch
...
```

**File Size:** ~100KB per dictionary (uncompressed)

**Embedding:** Files are embedded into the binary using `//go:embed` directive, ensuring zero external dependencies at runtime.

### Dependencies

- **External:** None (uses `embed` package from standard library)
- **Standard:** `bufio`, `embed`, `strings`
- **Assets:** Dictionary text files embedded via `//go:embed`

### Related Tasks

- GO-007: Create dictionary files (ru, en) - ✅ COMPLETED
- GO-008: Implement dictionary loader - ✅ COMPLETED

---

## UI Module

**Path:** `desktop/ui/`
**Status:** 🔄 Planned
**Tasks:** GO-015, GO-022, GO-023

### Purpose

Provide user interface elements including system tray, popup notifications, and settings window.

### Planned Files

```
ui/
├── tray.go           # System tray icon and menu
├── popup.go          # Replacement suggestion popup
├── settings.go       # Settings window (Fyne)
└── notifications.go  # System notifications
```

### System Tray

```go
// tray.go
package ui

type Tray struct {
    icon     []byte
    menu     *Menu
    config   *config.Config
    switcher *switcher.Switcher
}

func NewTray(cfg *config.Config, sw *switcher.Switcher) *Tray

// Run starts the system tray application
func (t *Tray) Run()

// SetEnabled updates the enabled state and icon
func (t *Tray) SetEnabled(enabled bool)

// ShowSettings opens the settings window
func (t *Tray) ShowSettings()
```

**Menu Structure:**
```
WTFKey v1.0.0
─────────────
✓ Enabled / ○ Disabled
Settings...
─────────────
Quit
```

### Popup Notifications

```go
// popup.go
package ui

type Popup struct {
    original    string
    suggestion  string
    timeout     int
    onConfirm   func()
    onDismiss   func()
}

func NewPopup(original, suggestion string, timeout int) *Popup

// Show displays the popup near cursor
func (p *Popup) Show()

// Dismiss closes the popup
func (p *Popup) Dismiss()

// OnConfirm sets callback for user confirmation
func (p *Popup) OnConfirm(callback func())
```

**Popup UI:**
```
┌─────────────────────────────┐
│ Did you mean:               │
│                             │
│ ghbdtn → привет             │
│                             │
│ [Enter] Accept  [Esc] Ignore│
└─────────────────────────────┘
```

### Settings Window

```go
// settings.go
package ui

import "fyne.io/fyne/v2/app"

type SettingsWindow struct {
    app    fyne.App
    window fyne.Window
    config *config.Config
}

func NewSettingsWindow(cfg *config.Config) *SettingsWindow

// Show displays the settings window
func (s *SettingsWindow) Show()

// Hide closes the settings window
func (s *SettingsWindow) Hide()

// SaveSettings persists changes to config
func (s *SettingsWindow) SaveSettings()
```

**Settings Tabs:**
1. **General** - Enable/disable, status indicator
2. **Languages** - Primary/secondary language selection
3. **Behavior** - Mode (popup/hotkey/auto), timeout, hotkey
4. **Exclusions** - Excluded applications list
5. **About** - Version, GitHub link, license

### System Notifications

```go
// notifications.go
package ui

type Notifier struct {
    enabled bool
}

func NewNotifier(enabled bool) *Notifier

// Notify shows a system notification
func (n *Notifier) Notify(title, message string)

// NotifyReplacement shows replacement notification
func (n *Notifier) NotifyReplacement(original, replacement string)
```

### Dependencies

- **External:** `fyne.io/fyne/v2` (GUI framework)
- **Platform:** System tray libraries (platform-specific)
- **Internal:** `config`, `switcher`

### Related Tasks

- GO-015: Implement basic system tray
- GO-022: Create settings window with Fyne
- GO-023: Implement notifications

---

## Assets Directory

**Path:** `desktop/assets/`
**Status:** 🔄 Planned
**Task:** GO-007

### Purpose

Store static resources including icons and dictionary files.

### Structure

```
assets/
├── icon.png              # Application icon (enabled state)
├── icon_disabled.png     # Application icon (disabled state)
└── dictionaries/
    ├── ru_common.txt     # 10,000 common Russian words
    └── en_common.txt     # 10,000 common English words
```

### Icon Specifications

- **Format:** PNG with transparency
- **Size:** 256x256 pixels (source), scaled for system tray
- **Variants:**
  - `icon.png` - Full color (enabled state)
  - `icon_disabled.png` - Grayscale or dimmed (disabled state)

### Embedding Assets

```go
package main

import _ "embed"

//go:embed assets/icon.png
var iconEnabled []byte

//go:embed assets/icon_disabled.png
var iconDisabled []byte

//go:embed assets/dictionaries/ru_common.txt
var ruDictionary string

//go:embed assets/dictionaries/en_common.txt
var enDictionary string
```

### Dictionary Files

**Format:** Plain text, UTF-8 encoded, one word per line

**Source:**
- Russian: Top 10k words from frequency analysis
- English: Top 10k words from common word lists

**Size:** ~100KB per dictionary (uncompressed)

### Related Tasks

- GO-007: Create dictionary files

---

## Layouts Directory

**Path:** `desktop/layouts/`
**Status:** 🔄 Planned
**Task:** GO-005

### Purpose

Store keyboard layout mapping files that define character-to-character conversions between different layouts.

### Structure

```
layouts/
├── ru_en.yaml            # Russian ↔ English QWERTY
├── de_en.yaml            # German ↔ English (future)
└── fr_en.yaml            # French ↔ English (future)
```

### Layout File Format

**File:** `ru_en.yaml`

```yaml
name: "Russian-English QWERTY"
from: "ru"
to: "en"
mapping:
  # Russian lowercase -> English keys
  'а': 'f'
  'б': ','
  'в': 'd'
  'г': 'u'
  'д': 'l'
  'е': 't'
  'ё': '`'
  'ж': ';'
  'з': 'p'
  'и': 'b'
  'й': 'q'
  'к': 'r'
  'л': 'k'
  'м': 'v'
  'н': 'y'
  'о': 'j'
  'п': 'g'
  'р': 'h'
  'с': 'c'
  'т': 'n'
  'у': 'e'
  'ф': 'a'
  'х': '['
  'ц': 'w'
  'ч': 'x'
  'ш': 'i'
  'щ': 'o'
  'ъ': ']'
  'ы': 's'
  'ь': 'm'
  'э': "'"
  'ю': '.'
  'я': 'z'
  # Russian uppercase -> English keys (Shift)
  'А': 'F'
  'Б': '<'
  'В': 'D'
  # ... (complete mapping)
```

### Bidirectional Conversion

The converter should support both directions:
- `ru -> en`: "привет" typed as "ru" on EN keyboard → "ghbdtn"
- `en -> ru`: "ghbdtn" typed as "en" on RU keyboard → "привет"

### Loading Layouts

```go
// In switcher/converter.go
func (c *Converter) LoadLayoutMap(path string) (*LayoutMap, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }

    var layoutMap LayoutMap
    if err := yaml.Unmarshal(data, &layoutMap); err != nil {
        return nil, err
    }

    // Create reverse mapping for bidirectional conversion
    layoutMap.ReverseMap = make(map[rune]rune)
    for from, to := range layoutMap.Map {
        layoutMap.ReverseMap[to] = from
    }

    return &layoutMap, nil
}
```

### Related Tasks

- GO-005: Create keyboard layout mapping (RU↔EN)
- GO-006: Implement layout converter using mappings

---

## Module Dependencies Graph

```
main.go
├── config/
│   └── (no internal dependencies)
├── dictionary/
│   └── (no internal dependencies)
├── keyboard/
│   ├── config (for excluded apps)
│   └── switcher (for input handling)
├── switcher/
│   ├── config (for settings)
│   ├── dictionary (for word checking)
│   └── keyboard (for text replacement)
└── ui/
    ├── config (for settings)
    └── switcher (for control)
```

---

## Development Roadmap by Module

### Phase 1: Foundation (Weeks 1-2)
- ✅ Main package entry point (GO-001)
- ✅ Config module (✅ GO-002, ✅ GO-003, ✅ GO-004)
- ✅ Layout mappings (✅ GO-005)
- ✅ Layout converter (✅ GO-006)
- ✅ Dictionary files and loader (✅ GO-007, ✅ GO-008)
- ✅ Wrong layout detector (✅ GO-009)

### Phase 2: Core Logic (Weeks 3-4)
- ✅ Switcher module - Complete (GO-012 ✅, GO-013 ✅)
- ✅ Keyboard interface (GO-010)
- ✅ Hotkey handler (GO-014)

### Phase 3: Platform Integration (Weeks 5-6)
- ✅ Windows keyboard hook (GO-011)
- ✅ Windows hotkey handler (GO-014)
- 🔄 macOS keyboard hook (GO-020)
- 🔄 Linux keyboard hook (GO-021)

### Phase 4: User Interface (Weeks 7-8)
- 🔄 System tray (GO-015)
- 🔄 Settings window (GO-022)
- 🔄 Notifications (GO-023)
- 🔄 Application exclusions (GO-019)

### Phase 5: Integration & Testing (Week 9)
- 🔄 Main integration (GO-016)
- 🔄 End-to-end testing
- 🔄 Performance optimization

---

## Testing Strategy by Module

### Config Module Tests
- Load valid configuration
- Handle missing configuration
- Create default configuration
- Save configuration
- Platform-specific paths

### Dictionary Module Tests
- Load dictionary files
- Check word existence
- Handle missing dictionaries
- Performance (lookup speed)

### Keyboard Module Tests
- Hook installation
- Input capture
- Application filtering
- Buffer management
- Platform-specific behavior

### Switcher Module Tests
- Wrong layout detection
- Layout conversion accuracy
- Text replacement
- Hotkey registration

### UI Module Tests
- System tray functionality
- Settings persistence
- Notification display
- User interaction flows

---

## Performance Considerations

### Dictionary Module
- Load dictionaries once at startup
- Use hash maps (map[string]bool) for O(1) lookup
- Target: <10ms word lookup

### Keyboard Module
- Minimize processing in hook callback
- Buffer management with bounded size
- Target: <10ms input latency

### Switcher Module
- Efficient layout conversion (map lookup)
- Avoid unnecessary string allocations
- Target: <5ms conversion time

### UI Module
- Lazy load settings window
- Async notification display
- Minimal tray update frequency

---

## References

- **Architecture:** `/ai_docs/development/go-desktop-architecture.md`
- **Setup Guide:** `/ai_docs/development/go-desktop-setup.md`
- **Product Requirements:** `/ai_docs/business/PRD.MD`
- **Task Breakdown:** `/ai_docs/tasks/go-desktop/`

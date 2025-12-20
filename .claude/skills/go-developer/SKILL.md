# WTFKey Go Developer Skill

| name | description | license |
|------|-------------|---------|
| wtfkey-go | Cross-platform keyboard layout switcher in Go | PolyForm Noncommercial 1.0.0 |

## Project Context

WTFKey — кроссплатформенная утилита для автоматического определения и исправления текста, набранного в неправильной раскладке клавиатуры.

**Repo:** github.com/johndolan615/wtfkey  
**Code location:** `desktop/`  
**Domain:** wtfkey.com

## Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.22+ |
| GUI | Fyne v2 |
| System Tray | Fyne built-in |
| Config | YAML (gopkg.in/yaml.v3) |
| Build | GoReleaser |

## Project Structure
```
wtfkey/
└── desktop/
    ├── main.go
    ├── go.mod
    ├── go.sum
    ├── .goreleaser.yaml
    ├── config/
    │   ├── config.go
    │   └── defaults.go
    ├── keyboard/
    │   ├── hook.go              # Interface
    │   ├── hook_windows.go      # Windows: SetWindowsHookEx
    │   ├── hook_darwin.go       # macOS: CGEventTap
    │   └── hook_linux.go        # Linux: X11 XRecord
    ├── switcher/
    │   ├── detector.go          # Wrong layout detection
    │   ├── converter.go         # Layout conversion
    │   └── replacer.go          # Text replacement
    ├── dictionary/
    │   ├── loader.go
    │   └── checker.go
    ├── ui/
    │   ├── tray.go
    │   ├── popup.go
    │   └── settings.go
    ├── assets/
    │   ├── icon.png
    │   ├── icon_disabled.png
    │   └── dictionaries/
    │       ├── ru_common.txt
    │       └── en_common.txt
    └── layouts/
        └── ru_en.yaml
```

## Coding Conventions

### Principles
1. **Simplicity:** Avoid abstractions until necessary
2. **Platform builds:** Use build tags for OS-specific code
3. **Single binary:** Embed all assets, no runtime dependencies
4. **Minimal deps:** Only essential libraries

### Code Style
```go
// Good: simple, readable
func (d *Detector) IsWrongLayout(text string) (bool, string) {
    if len(text) < d.config.MinWordLength {
        return false, ""
    }
    
    converted := d.converter.Convert(text)
    if d.dictionary.Contains(converted) {
        return true, converted
    }
    
    return false, ""
}

// Bad: over-abstracted
type LayoutAnalyzer interface {
    Analyze(input AnalysisInput) AnalysisResult
}
```

### Error Handling
```go
// Log and continue for non-critical errors
cfg, err := config.Load()
if err != nil {
    log.Printf("config load failed, using defaults: %v", err)
    cfg = config.Default()
}

// Fatal only for critical errors
hook, err := keyboard.NewHook()
if err != nil {
    log.Fatalf("cannot start keyboard hook: %v", err)
}
```

### Build Tags
```go
//go:build windows

package keyboard

import "golang.org/x/sys/windows"

func NewHook() (*Hook, error) {
    // Windows-specific
}
```

## Key Patterns

### Config
```go
// config/config.go
package config

import (
    "os"
    "path/filepath"
    "runtime"
    
    "gopkg.in/yaml.v3"
)

type Config struct {
    Enabled   bool      `yaml:"enabled"`
    Mode      string    `yaml:"mode"`
    Hotkey    string    `yaml:"hotkey"`
    Excluded  []string  `yaml:"excluded_apps"`
    Languages Languages `yaml:"languages"`
}

type Languages struct {
    Primary   string `yaml:"primary"`
    Secondary string `yaml:"secondary"`
}

func Load() (*Config, error) {
    data, err := os.ReadFile(Path())
    if err != nil {
        return Default(), nil
    }
    
    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }
    return &cfg, nil
}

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

func Path() string {
    switch runtime.GOOS {
    case "windows":
        return filepath.Join(os.Getenv("APPDATA"), "WTFKey", "config.yaml")
    case "darwin":
        home, _ := os.UserHomeDir()
        return filepath.Join(home, "Library", "Application Support", "WTFKey", "config.yaml")
    default:
        home, _ := os.UserHomeDir()
        return filepath.Join(home, ".config", "wtfkey", "config.yaml")
    }
}

func Default() *Config {
    return &Config{
        Enabled: true,
        Mode:    "popup",
        Hotkey:  "Ctrl+Shift+S",
        Languages: Languages{
            Primary:   "ru",
            Secondary: "en",
        },
        Excluded: []string{
            "Code.exe", "idea64.exe",
            "Terminal.app", "iTerm.app",
            "WindowsTerminal.exe",
        },
    }
}
```

### Keyboard Hook Interface
```go
// keyboard/hook.go
package keyboard

import "time"

type KeyEvent struct {
    Char      rune
    Timestamp time.Time
}

type Hook interface {
    Start() error
    Stop()
    Events() <-chan KeyEvent
}
```

### Layout Conversion
```go
// switcher/converter.go
package switcher

import "strings"

var ruToEn = map[rune]rune{
    'й': 'q', 'ц': 'w', 'у': 'e', 'к': 'r', 'е': 't',
    'н': 'y', 'г': 'u', 'ш': 'i', 'щ': 'o', 'з': 'p',
    'х': '[', 'ъ': ']', 'ф': 'a', 'ы': 's', 'в': 'd',
    'а': 'f', 'п': 'g', 'р': 'h', 'о': 'j', 'л': 'k',
    'д': 'l', 'ж': ';', 'э': '\'', 'я': 'z', 'ч': 'x',
    'с': 'c', 'м': 'v', 'и': 'b', 'т': 'n', 'ь': 'm',
    'б': ',', 'ю': '.', '.': '/', ',': '?',
}

var enToRu = make(map[rune]rune)

func init() {
    for ru, en := range ruToEn {
        enToRu[en] = ru
    }
}

type Converter struct{}

func NewConverter() *Converter {
    return &Converter{}
}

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
            result.WriteRune(r)
        }
    }
    return result.String()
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

### Dictionary Checker
```go
// dictionary/checker.go
package dictionary

import (
    "bufio"
    "embed"
    "strings"
)

//go:embed assets/dictionaries/*
var dictFS embed.FS

type Dictionary struct {
    words map[string]bool
}

func Load(lang string) (*Dictionary, error) {
    path := "assets/dictionaries/" + lang + "_common.txt"
    file, err := dictFS.Open(path)
    if err != nil {
        return nil, err
    }
    defer file.Close()
    
    d := &Dictionary{words: make(map[string]bool)}
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        word := strings.ToLower(strings.TrimSpace(scanner.Text()))
        if word != "" {
            d.words[word] = true
        }
    }
    
    return d, scanner.Err()
}

func (d *Dictionary) Contains(word string) bool {
    return d.words[strings.ToLower(word)]
}
```

### Fyne Settings Window
```go
// ui/settings.go
package ui

import (
    "fyne.io/fyne/v2"
    "fyne.io/fyne/v2/container"
    "fyne.io/fyne/v2/widget"
    
    "github.com/johndolan615/wtfkey/desktop/config"
)

func NewSettingsWindow(cfg *config.Config, onSave func()) fyne.Window {
    app := fyne.CurrentApp()
    win := app.NewWindow("WTFKey Settings")
    
    // Enable toggle
    enableCheck := widget.NewCheck("Enabled", func(v bool) {
        cfg.Enabled = v
    })
    enableCheck.SetChecked(cfg.Enabled)
    
    // Mode select
    modeSelect := widget.NewSelect(
        []string{"popup", "hotkey", "auto"},
        func(v string) { cfg.Mode = v },
    )
    modeSelect.SetSelected(cfg.Mode)
    
    // Hotkey entry
    hotkeyEntry := widget.NewEntry()
    hotkeyEntry.SetText(cfg.Hotkey)
    hotkeyEntry.OnChanged = func(v string) { cfg.Hotkey = v }
    
    // Save button
    saveBtn := widget.NewButton("Save", func() {
        if err := cfg.Save(); err != nil {
            fyne.LogError("Failed to save config", err)
            return
        }
        onSave()
        win.Close()
    })
    
    content := container.NewVBox(
        enableCheck,
        widget.NewSeparator(),
        widget.NewLabel("Mode"),
        modeSelect,
        widget.NewLabel("Hotkey"),
        hotkeyEntry,
        widget.NewSeparator(),
        saveBtn,
    )
    
    win.SetContent(content)
    win.Resize(fyne.NewSize(300, 250))
    return win
}
```

### System Tray
```go
// ui/tray.go
package ui

import (
    "fyne.io/fyne/v2"
    "fyne.io/fyne/v2/driver/desktop"
    
    "github.com/johndolan615/wtfkey/desktop/config"
)

func SetupTray(app fyne.App, cfg *config.Config, onToggle func(), onSettings func(), onQuit func()) {
    if desk, ok := app.(desktop.App); ok {
        menu := fyne.NewMenu("WTFKey",
            fyne.NewMenuItem("Toggle", onToggle),
            fyne.NewMenuItemSeparator(),
            fyne.NewMenuItem("Settings...", onSettings),
            fyne.NewMenuItemSeparator(),
            fyne.NewMenuItem("Quit", onQuit),
        )
        desk.SetSystemTrayMenu(menu)
    }
}
```

### Main Entry Point
```go
// main.go
package main

import (
    "log"
    
    "fyne.io/fyne/v2/app"
    
    "github.com/johndolan615/wtfkey/desktop/config"
    "github.com/johndolan615/wtfkey/desktop/keyboard"
    "github.com/johndolan615/wtfkey/desktop/switcher"
    "github.com/johndolan615/wtfkey/desktop/ui"
)

var version = "dev"

func main() {
    // Load config
    cfg, err := config.Load()
    if err != nil {
        log.Printf("Config error: %v, using defaults", err)
        cfg = config.Default()
    }
    
    // Create app
    a := app.New()
    a.SetIcon(resourceIconPng)
    
    // Setup components
    hook, err := keyboard.NewHook()
    if err != nil {
        log.Fatalf("Cannot create keyboard hook: %v", err)
    }
    
    detector := switcher.NewDetector(cfg)
    replacer := switcher.NewReplacer()
    
    // Setup tray
    ui.SetupTray(a, cfg,
        func() { cfg.Enabled = !cfg.Enabled },
        func() { ui.NewSettingsWindow(cfg, func() {}).Show() },
        func() { a.Quit() },
    )
    
    // Start hook
    if err := hook.Start(); err != nil {
        log.Fatalf("Cannot start keyboard hook: %v", err)
    }
    defer hook.Stop()
    
    // Event loop
    go func() {
        for event := range hook.Events() {
            if !cfg.Enabled {
                continue
            }
            
            if wrong, corrected := detector.Check(event); wrong {
                if cfg.Mode == "auto" {
                    replacer.Replace(corrected)
                } else if cfg.Mode == "popup" {
                    ui.ShowPopup(corrected, func() {
                        replacer.Replace(corrected)
                    })
                }
            }
        }
    }()
    
    a.Run()
}
```

## Dependencies
```go
// go.mod
module github.com/johndolan615/wtfkey/desktop

go 1.22

require (
    fyne.io/fyne/v2 v2.4.0
    gopkg.in/yaml.v3 v3.0.1
    golang.org/x/sys v0.15.0
)
```

## Build Commands
```bash
cd desktop

# Development
go run .

# Build current platform
go build -o wtfkey

# Cross-compile
GOOS=windows GOARCH=amd64 go build -o wtfkey.exe
GOOS=darwin GOARCH=amd64 go build -o wtfkey-mac
GOOS=linux GOARCH=amd64 go build -o wtfkey-linux

# Release (creates all binaries + GitHub release)
goreleaser release --clean
```

## Testing
```go
// switcher/detector_test.go
package switcher

import "testing"

func TestDetector_IsWrongLayout(t *testing.T) {
    cfg := &config.Config{
        Languages: config.Languages{Primary: "ru", Secondary: "en"},
    }
    d := NewDetector(cfg)
    
    tests := []struct {
        input     string
        wantWrong bool
        wantText  string
    }{
        {"ghbdtn", true, "привет"},
        {"привет", false, ""},
        {"hello", false, ""},
        {"ab", false, ""},  // too short
    }
    
    for _, tt := range tests {
        wrong, text := d.IsWrongLayout(tt.input)
        if wrong != tt.wantWrong || text != tt.wantText {
            t.Errorf("IsWrongLayout(%q) = %v, %q; want %v, %q",
                tt.input, wrong, text, tt.wantWrong, tt.wantText)
        }
    }
}
```

## Important Notes

1. **Permissions required:**
   - Windows: May need admin for some apps
   - macOS: System Preferences → Security → Privacy → Accessibility
   - Linux: Add user to `input` group or run as root

2. **No CGO if possible:** Pure Go preferred for easier cross-compilation

3. **Memory:** Load dictionary once at startup, keep in memory

4. **Performance targets:** <1% CPU idle, <10ms input latency, <30MB RAM
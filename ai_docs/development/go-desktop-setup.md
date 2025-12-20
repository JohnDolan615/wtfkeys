# WTFKey Desktop - Setup Guide

**Version:** 1.0
**Last Updated:** 2025-12-19
**Status:** Initial Setup Complete

---

## Overview

This guide documents the initial setup process for the WTFKey desktop application and provides instructions for getting started with development.

---

## Prerequisites

### Required Software

| Software | Minimum Version | Recommended | Purpose |
|----------|----------------|-------------|---------|
| **Go** | 1.22 | 1.25.5+ | Primary language |
| **Git** | 2.0+ | Latest | Version control |
| **Make** | Any | Latest | Build automation (optional) |

### Platform-Specific Requirements

#### Windows
- Windows 10 or later
- Visual Studio Build Tools (for CGo, if needed)
- Administrator privileges (for keyboard hooks)

#### macOS
- macOS 11 (Big Sur) or later
- Xcode Command Line Tools: `xcode-select --install`
- Accessibility permissions will be requested at runtime

#### Linux
- X11 display server (Wayland support future)
- Development libraries: `libx11-dev`, `libxtst-dev`
- Install on Ubuntu/Debian: `sudo apt-get install libx11-dev libxtst-dev`

### Checking Go Installation

```bash
go version
# Should output: go version go1.25.5 or later
```

If Go is not installed:
- **Download:** https://go.dev/dl/
- **Install:** Follow platform-specific instructions
- **Verify:** Run `go version` again

---

## Initial Project Setup

### Task GO-001: Project Setup

This section documents the completed initial setup (Task GO-001).

#### Step 1: Create Desktop Directory

From the project root (`/Users/johnndolan/Documents/projects/WTFKey/`):

```bash
mkdir desktop
cd desktop
```

#### Step 2: Initialize Go Module

```bash
go mod init github.com/johndolan615/wtfkey/desktop
```

**Output:**
```
go: creating new go.mod: module github.com/johndolan615/wtfkey/desktop
```

**Result:** Creates `/desktop/go.mod` with:
```go
module github.com/johndolan615/wtfkey/desktop

go 1.25.5
```

#### Step 3: Create Directory Structure

```bash
mkdir -p config keyboard switcher dictionary ui assets layouts
```

**Created directories:**
- `config/` - Configuration loading and management
- `keyboard/` - Platform-specific keyboard hook implementations
- `switcher/` - Layout detection and text conversion logic
- `dictionary/` - Word dictionary loading and checking
- `ui/` - User interface components (Fyne)
- `assets/` - Static resources (icons, dictionaries)
- `layouts/` - Keyboard layout mapping files

**Verification:**
```bash
ls -la
```

Expected output:
```
drwxr-xr-x  assets/
drwxr-xr-x  config/
drwxr-xr-x  dictionary/
-rw-r--r--  go.mod
drwxr-xr-x  keyboard/
drwxr-xr-x  layouts/
-rw-------  main.go
drwxr-xr-x  switcher/
drwxr-xr-x  ui/
```

#### Step 4: Create Main Entry Point

Create `/desktop/main.go`:

```go
package main

import "fmt"

var version = "dev"

func main() {
	fmt.Printf("WTFKey %s\n", version)
}
```

**Purpose:**
- Establishes application entry point
- Defines version variable (set during build)
- Provides basic execution verification

#### Step 5: Verify Build

```bash
go build
```

**Expected output:** No errors, creates `wtfkey` binary (or `wtfkey.exe` on Windows)

**Run verification:**
```bash
./wtfkey
# Output: WTFKey dev
```

#### Step 6: Clean Up

```bash
# Remove test binary (not committed to git)
rm wtfkey
# or on Windows: del wtfkey.exe
```

---

## Project Structure After Setup

```
desktop/
├── assets/                     # Empty, will contain dictionaries and icons
├── config/                     # Empty, will contain config management code
├── dictionary/                 # Empty, will contain dictionary loading code
├── go.mod                      # Go module definition
├── keyboard/                   # Empty, will contain keyboard hook code
├── layouts/                    # Empty, will contain layout mapping files
├── main.go                     # Application entry point
├── switcher/                   # Empty, will contain detection/conversion code
└── ui/                         # Empty, will contain UI code
```

---

## Development Workflow

### Running the Application

```bash
# From desktop/ directory
go run .
```

**Expected output:** `WTFKey dev`

### Building a Binary

```bash
# Development build
go build

# Build with custom output name
go build -o wtfkey-dev

# Build with version information
go build -ldflags "-X main.version=0.1.0"

# Cross-compile for Windows (from macOS/Linux)
GOOS=windows GOARCH=amd64 go build -o wtfkey.exe

# Cross-compile for macOS (from Windows/Linux)
GOOS=darwin GOARCH=amd64 go build -o wtfkey-mac
```

### Managing Dependencies

```bash
# Download all dependencies
go mod download

# Add a new dependency (example)
go get github.com/example/package

# Update dependencies
go get -u ./...

# Clean up unused dependencies
go mod tidy

# Verify dependencies
go mod verify
```

### Code Organization Best Practices

1. **Keep main.go minimal:** Use it only for initialization
2. **One package per directory:** Each subdirectory is a Go package
3. **Internal packages:** Use `internal/` for non-exported packages
4. **Test files:** Name tests `*_test.go` alongside source files
5. **Platform-specific files:** Use build tags (e.g., `hook_windows.go`)

---

## Common Development Tasks

### Adding a New Package

Example: Creating the config package

```bash
cd desktop/config
```

Create `config.go`:
```go
package config

// Config holds application configuration
type Config struct {
    Enabled bool
    Language string
}

// Load loads configuration from file
func Load(path string) (*Config, error) {
    // Implementation here
    return &Config{Enabled: true}, nil
}
```

Update `main.go`:
```go
package main

import (
    "fmt"
    "github.com/johndolan615/wtfkey/desktop/config"
)

func main() {
    cfg, _ := config.Load("config.yaml")
    fmt.Printf("WTFKey - Enabled: %v\n", cfg.Enabled)
}
```

Build and test:
```bash
go build
./wtfkey
```

### Adding Platform-Specific Code

Example: Platform-specific keyboard hooks

Create files with build tags:

**keyboard/hook.go** (common interface):
```go
package keyboard

// Hook defines the keyboard hook interface
type Hook interface {
    Start() error
    Stop() error
}
```

**keyboard/hook_windows.go**:
```go
//go:build windows

package keyboard

import "fmt"

type windowsHook struct{}

func NewHook() Hook {
    return &windowsHook{}
}

func (h *windowsHook) Start() error {
    fmt.Println("Starting Windows keyboard hook")
    return nil
}

func (h *windowsHook) Stop() error {
    return nil
}
```

**keyboard/hook_darwin.go**:
```go
//go:build darwin

package keyboard

import "fmt"

type darwinHook struct{}

func NewHook() Hook {
    return &darwinHook{}
}

func (h *darwinHook) Start() error {
    fmt.Println("Starting macOS keyboard hook")
    return nil
}

func (h *darwinHook) Stop() error {
    return nil
}
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for specific package
go test ./config

# Run specific test
go test -run TestConfigLoad ./config

# Verbose output
go test -v ./...
```

### Code Quality

```bash
# Format all code
go fmt ./...

# Run linter (install: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
golangci-lint run

# Check for common mistakes
go vet ./...
```

---

## Troubleshooting

### Issue: "go: command not found"

**Solution:** Go is not installed or not in PATH
- Install Go from https://go.dev/dl/
- Add Go bin directory to PATH
- Restart terminal

### Issue: "package X is not in GOROOT"

**Solution:** Missing dependencies
```bash
go mod download
go mod tidy
```

### Issue: Build fails with CGo errors

**Solution:** Missing C compiler
- **Windows:** Install Visual Studio Build Tools
- **macOS:** Install Xcode Command Line Tools (`xcode-select --install`)
- **Linux:** Install `build-essential` (`sudo apt-get install build-essential`)

### Issue: Module path mismatch

**Solution:** Ensure you're in the correct directory
```bash
pwd
# Should output: /Users/johnndolan/Documents/projects/WTFKey/desktop
```

### Issue: Permission denied when running binary

**Solution:** Make binary executable
```bash
chmod +x wtfkey
./wtfkey
```

---

## Next Steps

After completing the initial setup, the next development tasks are:

1. **GO-002:** Define configuration schema (`config/config.go`)
2. **GO-003:** Implement platform-specific config paths
3. **GO-004:** Add YAML config loading and saving
4. **GO-005:** Create keyboard layout mappings (RU↔EN)
5. **GO-006:** Implement layout converter logic

See `/ai_docs/tasks/go-desktop/` for detailed task breakdown.

---

## Configuration Management

### Expected Config File Location

| Platform | Path |
|----------|------|
| **Windows** | `%APPDATA%\WTFKey\config.yaml` |
| **macOS** | `~/Library/Application Support/WTFKey/config.yaml` |
| **Linux** | `~/.config/wtfkey/config.yaml` |

### Default Configuration (Future)

The application will create a default `config.yaml` if none exists:

```yaml
version: 1

enabled: true

languages:
  primary: "ru"
  secondary: "en"
  additional_pairs: []

behavior:
  mode: "popup"
  popup_timeout_ms: 3000
  hotkey: "Ctrl+Shift+S"

detection:
  min_word_length: 3
  use_dictionary: true

excluded_apps:
  - "Code.exe"
  - "idea64.exe"
  - "Terminal.app"
  - "iTerm.app"
  - "WindowsTerminal.exe"

ui:
  start_minimized: true
  show_notifications: true
```

---

## Build Optimization

### Reducing Binary Size

```bash
# Strip debug symbols and disable DWARF
go build -ldflags "-s -w" -o wtfkey

# Further compression with UPX (optional)
upx --best --lzma wtfkey
```

### Embedding Assets

Use Go 1.16+ embed directive:

```go
package main

import _ "embed"

//go:embed assets/icon.png
var iconData []byte
```

---

## IDE Setup Recommendations

### Visual Studio Code

Recommended extensions:
- **Go** (golang.go) - Official Go extension
- **Go Test Explorer** - Test management
- **Error Lens** - Inline error display

Settings (`.vscode/settings.json`):
```json
{
  "go.useLanguageServer": true,
  "go.lintTool": "golangci-lint",
  "go.lintOnSave": "package",
  "editor.formatOnSave": true
}
```

### GoLand / IntelliJ IDEA

1. Open `desktop/` as project root
2. Enable Go module support (automatic)
3. Configure Go version in Project Structure
4. Enable "Format on save"

---

## References

- **Architecture Documentation:** `/ai_docs/development/go-desktop-architecture.md`
- **Module Reference:** `/ai_docs/development/go-desktop-modules.md`
- **Task List:** `/ai_docs/tasks/go-desktop/001-project-setup.md`
- **Product Requirements:** `/ai_docs/business/PRD.MD`
- **Go Documentation:** https://go.dev/doc/
- **Go Modules Guide:** https://go.dev/blog/using-go-modules

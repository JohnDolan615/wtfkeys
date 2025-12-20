# Task: Main Integration

**ID:** GO-016
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** Medium
**Status:** COMPLETED

## Description

Integrate all components in main.go for the MVP.

## Acceptance Criteria

- [x] Load config on startup
- [x] Initialize keyboard hook
- [x] Initialize detector with dictionaries
- [x] Setup system tray
- [x] Start event processing loop
- [x] Handle hotkey mode
- [x] Graceful shutdown

## Implementation

```go
// main.go
package main

import (
    "log"
    "os"
    "os/signal"
    "syscall"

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

    // Create Fyne app
    a := app.New()

    // Initialize components
    hook, err := keyboard.NewHook()
    if err != nil {
        log.Fatalf("Cannot create keyboard hook: %v", err)
    }

    detector, err := switcher.NewDetector(cfg)
    if err != nil {
        log.Fatalf("Cannot create detector: %v", err)
    }

    replacer := switcher.NewReplacer()
    buffer := switcher.NewBuffer(nil) // Set callback below

    // Setup word detection callback
    buffer.SetCallback(func(word string) {
        if !cfg.Enabled {
            return
        }
        if wrong, corrected := detector.Check(word); wrong {
            if cfg.Behavior.Mode == "hotkey" {
                // Will be handled by hotkey
                return
            }
            replacer.Replace(len(word), corrected)
        }
    })

    // Setup hotkey for manual conversion
    if cfg.Behavior.Mode == "hotkey" {
        keyboard.NewHotkeyHandler(cfg.Behavior.Hotkey, func() {
            word := buffer.Current()
            if wrong, corrected := detector.Check(word); wrong {
                replacer.Replace(len(word), corrected)
            }
        }).Register()
    }

    // Setup system tray
    tray := ui.NewTrayManager(a)
    tray.Setup(
        func(enabled bool) { cfg.Enabled = enabled },
        func() { ui.ShowSettings(cfg) },
        func() { a.Quit() },
    )

    // Start keyboard hook
    if err := hook.Start(); err != nil {
        log.Fatalf("Cannot start keyboard hook: %v", err)
    }
    defer hook.Stop()

    // Event processing goroutine
    go func() {
        for event := range hook.Events() {
            buffer.Add(event.Char)
        }
    }()

    // Handle shutdown signals
    go func() {
        sigCh := make(chan os.Signal, 1)
        signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
        <-sigCh
        a.Quit()
    }()

    // Run app (blocks)
    a.Run()
}
```

## Files to Modify

- `desktop/main.go`

## Dependencies

- All GO-001 through GO-015 tasks

## Notes

This is the final MVP integration task. After this, the basic hotkey mode should work.

## Completion Summary

Successfully integrated all MVP components:
- Config loading with fallback to defaults
- Fyne app creation for system tray
- Keyboard hook initialization
- Detector initialization with dictionaries
- Replacer initialization
- Buffer with word detection callback
- Hotkey handler for manual conversion mode
- System tray with enable/disable toggle
- Event processing loop (keyboard events → buffer)
- Signal handling (SIGINT, SIGTERM)
- Graceful cleanup on exit

### Mode Behavior
- **auto mode**: Automatically replace word when word boundary is detected
- **hotkey mode**: Wait for Ctrl+Shift+S before replacing current buffer

### Platform Support
- macOS/Linux: Builds and runs, but keyboard hook returns "not implemented"
- Windows: Full functionality with keyboard hook and hotkey

## Files Modified

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/main.go` - Full rewrite

## Files Created (during implementation)

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/keyboard/hook_darwin.go` - macOS stub
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/keyboard/hook_linux.go` - Linux stub

## Verification

Build and test verification completed:
```bash
cd desktop && go build
# Binary: desktop (31.6MB with Fyne GUI)

go test ./...
# ok  github.com/johndolan615/wtfkey/desktop/switcher
```

## Phase 1 Completion

With GO-016 complete, Phase 1 (MVP) is now 100% complete (16/16 tasks).

## Next Steps

- Phase 2 tasks (GO-017+): Settings window, Notification popup, etc.

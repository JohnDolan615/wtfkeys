# Task: System Tray (Basic)

**ID:** GO-015
**Phase:** 1 - MVP
**Priority:** High
**Estimated Complexity:** Medium
**Status:** COMPLETED

## Description

Implement basic system tray icon with menu using Fyne.

## Acceptance Criteria

- [x] App runs in system tray
- [x] Icon visible in tray (using Fyne default)
- [x] Menu: Toggle (Enabled/Disabled), Settings, Quit
- [x] Different text for enabled/disabled state
- [x] Works with Fyne desktop.App interface

## Menu Structure

```
WTFKey v1.0.0
─────────────
✓ Enabled / ○ Disabled
Settings...
─────────────
Quit
```

## Implementation

```go
// ui/tray.go
package ui

import (
    "fyne.io/fyne/v2"
    "fyne.io/fyne/v2/driver/desktop"
)

type TrayManager struct {
    app        fyne.App
    enabled    bool
    onToggle   func(bool)
    onSettings func()
    onQuit     func()
}

func NewTrayManager(app fyne.App) *TrayManager {
    return &TrayManager{app: app, enabled: true}
}

func (t *TrayManager) Setup(onToggle func(bool), onSettings, onQuit func()) {
    t.onToggle = onToggle
    t.onSettings = onSettings
    t.onQuit = onQuit

    if desk, ok := t.app.(desktop.App); ok {
        t.updateMenu(desk)
    }
}

func (t *TrayManager) updateMenu(desk desktop.App) {
    statusText := "✓ Enabled"
    if !t.enabled {
        statusText = "○ Disabled"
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

func (t *TrayManager) SetEnabled(enabled bool) {
    t.enabled = enabled
    if desk, ok := t.app.(desktop.App); ok {
        t.updateMenu(desk)
    }
}
```

## Dependencies Required

```bash
go get fyne.io/fyne/v2
```

## Icon Files Needed

- `assets/icon.png` - Normal icon (enabled)
- `assets/icon_disabled.png` - Grayed out icon (disabled)

## Files to Create

- `desktop/ui/tray.go`
- `desktop/assets/icon.png`
- `desktop/assets/icon_disabled.png`

## Dependencies

- GO-001 (Project Setup) - COMPLETED
- Fyne v2 library - Added via `go get fyne.io/fyne/v2`

## Completion Summary

Successfully implemented system tray with Fyne:
- `TrayManager` struct with `Setup()`, `SetEnabled()`, `IsEnabled()` methods
- `NewTrayManager(app fyne.App)` factory function
- Menu items: Toggle (Enabled/Disabled), Settings..., Quit
- Uses `desktop.App` interface for system tray support
- Menu dynamically updates when enabled state changes

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/ui/tray.go`

## Verification

Build verification completed:
```bash
cd desktop && go build
# Binary: desktop (31.6MB with Fyne GUI)
```

## Next Steps

- GO-016: Main Integration

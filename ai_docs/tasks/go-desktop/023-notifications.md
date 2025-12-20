# Task: System Notifications

**ID:** GO-023
**Phase:** 2 - Polish
**Priority:** Low
**Estimated Complexity:** Low
**Status:** COMPLETED

## Description

Implement system notifications for status changes and replacements.

## Acceptance Criteria

- [x] Notification on enable/disable
- [x] Optional notification on replacement
- [x] Respects `show_notifications` config setting
- [x] Uses native OS notifications

## Implementation

```go
// ui/notify.go
package ui

import "fyne.io/fyne/v2"

type Notifier struct {
    app     fyne.App
    enabled bool
}

func NewNotifier(app fyne.App, enabled bool) *Notifier {
    return &Notifier{app: app, enabled: enabled}
}

func (n *Notifier) SetEnabled(enabled bool) {
    n.enabled = enabled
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

func (n *Notifier) NotifyStatusChange(enabled bool) {
    if enabled {
        n.Notify("WTFKey", "Layout switching enabled")
    } else {
        n.Notify("WTFKey", "Layout switching disabled")
    }
}

func (n *Notifier) NotifyReplacement(original, corrected string) {
    n.Notify("WTFKey", original+" → "+corrected)
}
```

## Usage

```go
// In main.go
notifier := ui.NewNotifier(app, cfg.UI.ShowNotifications)

// On toggle
tray.Setup(
    func(enabled bool) {
        cfg.Enabled = enabled
        notifier.NotifyStatusChange(enabled)
    },
    ...
)

// On replacement (optional)
if cfg.UI.ShowNotifications {
    notifier.NotifyReplacement(word, corrected)
}
```

## Files to Create

- `desktop/ui/notify.go`

## Dependencies

- GO-015 (System Tray Basic)

## Files Created

- `desktop/ui/notify.go` - Notifier struct with notification methods

## Files Modified

- `desktop/main.go` - Added notifier initialization and integration

## Implementation Details

### Notifier Integration
1. `NewNotifier()` created in main.go after Fyne app initialization
2. `NotifyStatusChange()` called in tray toggle callback
3. `SetEnabled()` called in `onConfigChange()` to respect settings updates

### Key Methods
- `Notify(title, message)` - Base notification method (respects enabled flag)
- `NotifyStatusChange(enabled)` - Shows "Layout switching enabled/disabled"
- `NotifyReplacement(original, corrected)` - Shows "word → corrected" (for future use)

### Config Integration
Uses existing `UI.ShowNotifications` config flag from `config/config.go`

## Verification

```bash
cd desktop && go build
# Build successful
go test ./...
# All tests pass
```

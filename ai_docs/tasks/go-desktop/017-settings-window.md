# Task: Settings Window (Fyne)

**ID:** GO-017
**Phase:** 2 - Polish
**Priority:** High
**Estimated Complexity:** Medium
**Status:** COMPLETED

## Description

Create settings window using Fyne with tabs for different settings categories.

## Acceptance Criteria

- [x] Opens from system tray "Settings..."
- [x] Tab: General (enable/disable, status)
- [x] Tab: Languages (primary/secondary)
- [x] Tab: Behavior (mode, timeout, hotkey)
- [x] Tab: Exclusions (app list)
- [x] Tab: About (version, links)
- [x] Save button persists to config.yaml
- [x] Changes apply without restart

## Implementation

Created `SettingsWindow` struct with full-featured tabbed interface:

```go
type SettingsWindow struct {
    window   fyne.Window
    cfg      *config.Config
    onChange func(*config.Config)

    // Widgets for reading values on save
    enabledCheck      *widget.Check
    startMinimized    *widget.Check
    showNotifications *widget.Check
    primarySelect     *widget.Select
    secondarySelect   *widget.Select
    modeSelect        *widget.Select
    timeoutSlider     *widget.Slider
    hotkeyEntry       *widget.Entry
    minWordLength     *widget.Entry
    useDictionary     *widget.Check
    exclusions        []string
    exclusionsList    *widget.List
}

func NewSettingsWindow(app fyne.App, cfg *config.Config, onChange func(*config.Config)) *SettingsWindow
func (sw *SettingsWindow) Show()
func (sw *SettingsWindow) Hide()
```

### Tab Structure

```
[General] [Languages] [Behavior] [Exclusions] [About]

General:
├─ [x] Enable WTFKey
├─ Status description
├─ [x] Start minimized to tray
└─ [x] Show notifications

Languages:
├─ Primary: [Russian (ru) ▼]
└─ Secondary: [English (en) ▼]

Behavior:
├─ Mode: [popup ▼] with dynamic help text
├─ Timeout: [━━━━○━━━━] 3.0s
├─ Hotkey: [Ctrl+Shift+S]
├─ Min word length: [3]
└─ [x] Use dictionary validation

Exclusions:
├─ WTFKey will not run in these apps:
├─ [Code.exe        ] [X]
├─ [idea64.exe      ] [X]
└─ [________________] [Add]

About:
├─ WTFKey v1.0.0-mvp
├─ Keyboard layout switcher
├─ [GitHub Repository] (link)
├─ [Report Issue] (link)
└─ License info

[Cancel] [Save]
```

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/ui/settings.go`

## Files Modified

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/main.go` - Added settings window initialization and onConfigChange handler

## Dependencies

- GO-015 (System Tray Basic) - COMPLETED
- GO-004 (Config Load/Save) - COMPLETED

## Completion Summary

Successfully implemented a full settings window with:

1. **5 Tabs**: General, Languages, Behavior, Exclusions, About
2. **General Tab**: Enable/disable toggle, startup options
3. **Languages Tab**: Primary/secondary language selection
4. **Behavior Tab**:
   - Mode selection (popup/auto/hotkey) with dynamic help text
   - Popup timeout slider (1-10 seconds)
   - Hotkey entry field
   - Min word length and dictionary toggle
5. **Exclusions Tab**:
   - List with remove buttons
   - Add new app entry
6. **About Tab**: Version, description, GitHub links, license
7. **Save/Cancel buttons**: Persist changes or discard
8. **Live Config Reload**: Changes apply immediately via onConfigChange callback
9. **Hotkey Mode Switching**: Automatically registers/unregisters hotkey when mode changes

## Verification

Build verification completed:
```bash
cd desktop && go build
# Binary builds successfully (31.6MB with Fyne GUI)

go test ./...
# ok  github.com/johndolan615/wtfkey/desktop/switcher
```

## Next Steps

- GO-019: Notification popup (visual feedback for corrections)

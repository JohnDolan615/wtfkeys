# Settings Window Specification

**Component:** SettingsWindow
**File:** `/ui/settings.go`
**Framework:** Fyne v2
**Status:** Implemented (GO-017)
**Last Updated:** December 19, 2025

## Overview

The Settings Window provides a comprehensive, user-friendly interface for configuring all aspects of WTFKey behavior. Built with Fyne v2, it offers a tabbed interface with form-based controls for all configuration options.

## Design Philosophy

### Core Principles

1. **Immediate Feedback:** Changes visible but not applied until Save
2. **Non-Destructive:** Cancel button reverts all changes
3. **Contextual Help:** Dynamic help text explains options
4. **Validation:** Input validation with error dialogs
5. **Live Reload:** Changes take effect without restart

### User Experience Goals

- Intuitive tab organization by feature category
- Clear labeling and help text
- Standard save/cancel pattern
- Keyboard navigation support
- Consistent with OS conventions (via Fyne)

---

## Architecture

### Component Structure

```go
type SettingsWindow struct {
    window   fyne.Window
    cfg      *config.Config
    onChange func(*config.Config)

    // Widget references for reading values on save
    enabledCheck      *widget.Check
    startMinimized    *widget.Check
    showNotifications *widget.Check
    primarySelect     *widget.Select
    secondarySelect   *widget.Select
    modeSelect        *widget.Select
    timeoutSlider     *widget.Slider
    timeoutLabel      *widget.Label
    hotkeyEntry       *widget.Entry
    minWordLength     *widget.Entry
    useDictionary     *widget.Check
    exclusions        []string
    exclusionsList    *widget.List
}
```

### Lifecycle

**Creation:**
```go
settingsWindow = ui.NewSettingsWindow(app, cfg, onConfigChange)
```

**Display:**
```go
settingsWindow.Show()  // From tray callback
```

**Save Flow:**
1. User clicks Save button
2. `onSave()` reads widget values
3. Updates config struct
4. Calls `cfg.Save()` to persist YAML
5. Invokes `onChange(cfg)` callback
6. Hides window

**Cancel Flow:**
1. User clicks Cancel or closes window
2. Widget values discarded
3. Window hidden
4. Config unchanged

---

## Tab Organization

### 1. General Tab

**Purpose:** Master controls and startup behavior

**Controls:**
- **Enable WTFKey** (Checkbox)
  - Binds to: `cfg.Enabled`
  - Effect: Master on/off toggle
  - Status text shows current state

- **Start minimized to tray** (Checkbox)
  - Binds to: `cfg.UI.StartMinimized`
  - Effect: Launch behavior (show window vs. tray only)

- **Show notifications** (Checkbox)
  - Binds to: `cfg.UI.ShowNotifications`
  - Effect: Enable/disable notification popups

**Layout:**
```
┌────────────────────────────────┐
│ Status                         │
│ [x] Enable WTFKey              │
│ WTFKey monitors keyboard...    │
└────────────────────────────────┘

┌────────────────────────────────┐
│ Startup                        │
│ [x] Start minimized to tray    │
│ [x] Show notifications         │
└────────────────────────────────┘
```

---

### 2. Languages Tab

**Purpose:** Configure primary and secondary language pair

**Controls:**
- **Primary Language** (Dropdown)
  - Options: "Russian (ru)", "English (en)"
  - Binds to: `cfg.Languages.Primary`
  - Default: Based on user's current primary

- **Secondary Language** (Dropdown)
  - Options: "Russian (ru)", "English (en)"
  - Binds to: `cfg.Languages.Secondary`
  - Default: Based on user's current secondary

**Help Text:**
> "Primary language is checked first for dictionary matches.
> WTFKey detects when you type in the wrong keyboard layout."

**Future Enhancement:**
- Support for 3+ languages
- Dynamic language pair management
- Language-specific settings

**Layout:**
```
┌────────────────────────────────┐
│ Language Pair                  │
│ Primary:    [Russian (ru)  ▼]  │
│ Secondary:  [English (en)  ▼]  │
└────────────────────────────────┘

Primary language is checked first...
```

---

### 3. Behavior Tab

**Purpose:** Configure detection and correction behavior

#### Mode Settings

**Mode Selector** (Dropdown)
- Options: "popup", "auto", "hotkey"
- Binds to: `cfg.Behavior.Mode`
- Dynamic help text updates on selection

**Mode Descriptions:**

- **popup:** "Show a confirmation popup before replacing text"
  - User control: See correction, choose to apply
  - Best for: Careful typing, learning, unfamiliar words

- **auto:** "Automatically replace text without confirmation"
  - Immediate correction on word boundaries
  - Best for: Experienced users, trusted dictionaries

- **hotkey:** "Replace text only when hotkey is pressed"
  - Manual trigger after typing
  - Best for: Selective correction, specific situations

#### Popup Settings

**Timeout Slider** (1-10 seconds, 0.5 step)
- Binds to: `cfg.Behavior.PopupTimeoutMs`
- Shows: Current value in seconds (e.g., "3.0s")
- Effect: Auto-dismiss time for popup mode
- Range: 1000ms to 10000ms

#### Hotkey Settings

**Hotkey Entry** (Text input)
- Binds to: `cfg.Behavior.Hotkey`
- Placeholder: "Ctrl+Shift+S"
- Format: "Modifier+Key" (e.g., "Ctrl+Space", "Alt+K")
- Validation: None (accepted as-is, validated on registration)

#### Detection Settings

**Min Word Length** (Number input)
- Binds to: `cfg.Detection.MinWordLength`
- Default: 3
- Effect: Ignore words shorter than this
- Validation: Must be positive integer

**Use Dictionary Validation** (Checkbox)
- Binds to: `cfg.Detection.UseDictionary`
- Effect: Enable/disable dictionary checking
- Unchecked: Character mapping only (faster, less accurate)

**Layout:**
```
┌────────────────────────────────┐
│ Mode                           │
│ Mode: [popup ▼]                │
│ Show a confirmation popup...   │
└────────────────────────────────┘

┌────────────────────────────────┐
│ Popup Settings                 │
│ Timeout: [====●=======] 3.0s   │
│ How long to show the popup...  │
└────────────────────────────────┘

┌────────────────────────────────┐
│ Hotkey Settings                │
│ Hotkey: [Ctrl+Shift+S]         │
│ Key combination to trigger...  │
└────────────────────────────────┘

┌────────────────────────────────┐
│ Detection                      │
│ Min word length: [3]           │
│ [x] Use dictionary validation  │
└────────────────────────────────┘
```

---

### 4. Exclusions Tab

**Purpose:** Manage application exclusion list

**Controls:**
- **Exclusions List** (Scrollable list with delete buttons)
  - Shows: Current excluded applications
  - Action: Click X to remove
  - Binds to: `cfg.ExcludedApps` (string array)

- **Add Entry** (Text input + button)
  - Placeholder: "Application name (e.g., Code.exe)"
  - Button: "Add"
  - Action: Append to exclusions list

**Behavior:**
- WTFKey will not monitor keyboard input in these applications
- Useful for: IDEs, password managers, terminal emulators
- Case-sensitive matching (platform-dependent)

**User Flow:**
1. Type application name in entry field
2. Click "Add" button
3. Application appears in list
4. Click "X" next to any item to remove
5. Click "Save" to persist changes

**Layout:**
```
WTFKey will not run in these applications

┌────────────────────────────────┐
│ Code.exe                   [X] │
│ KeePass.exe                [X] │
│ Terminal.app               [X] │
└────────────────────────────────┘

[Application name (e.g., Code.exe)] [Add]
```

---

### 5. About Tab

**Purpose:** Version info, links, and licensing

**Content:**

**Version Card:**
- Version: 1.0.0-mvp
- Description: Keyboard layout switcher for Russian/English
- Purpose statement

**Links Card:**
- GitHub Repository (hyperlink)
- Report Issue (hyperlink to GitHub issues)

**License Card:**
- License name: PolyForm Noncommercial 1.0.0

**Layout:**
```
┌────────────────────────────────┐
│ WTFKey                         │
│ Version: 1.0.0-mvp             │
│ Keyboard layout switcher...    │
│                                │
│ Automatically detects when...  │
└────────────────────────────────┘

┌────────────────────────────────┐
│ Links                          │
│ GitHub Repository              │
│ Report Issue                   │
└────────────────────────────────┘

┌────────────────────────────────┐
│ License                        │
│ PolyForm Noncommercial 1.0.0   │
└────────────────────────────────┘
```

---

## Button Bar

Located at bottom of window, below tabs:

```
                        [Cancel] [Save]
```

**Cancel Button:**
- Standard importance
- Action: Hide window, discard changes
- Keyboard: Esc (future enhancement)

**Save Button:**
- High importance (highlighted)
- Action: Validate, save, notify main app, hide window
- Keyboard: Enter when focused (future enhancement)

---

## Implementation Details

### Widget State Management

**Pattern:** Store widget references as struct fields

```go
// During creation
sw.enabledCheck = widget.NewCheck("Enable WTFKey", nil)
sw.enabledCheck.Checked = sw.cfg.Enabled

// On save
sw.cfg.Enabled = sw.enabledCheck.Checked
```

**Reason:** Widgets don't support two-way binding in Fyne, so we explicitly read values on save.

### Config Persistence

**Save Flow:**
```go
func (sw *SettingsWindow) onSave() {
    // 1. Read all widget values
    sw.cfg.Enabled = sw.enabledCheck.Checked
    sw.cfg.Behavior.Mode = sw.modeSelect.Selected
    // ...

    // 2. Validate
    var minLen int
    if _, err := fmt.Sscanf(sw.minWordLength.Text, "%d", &minLen); err == nil {
        sw.cfg.Detection.MinWordLength = minLen
    } else {
        dialog.ShowError(err, sw.window)
        return
    }

    // 3. Save to YAML file
    if err := sw.cfg.Save(); err != nil {
        dialog.ShowError(err, sw.window)
        return
    }

    // 4. Notify main app
    if sw.onChange != nil {
        sw.onChange(sw.cfg)
    }

    // 5. Hide window
    sw.window.Hide()
}
```

### Config Reload on Show

**Pattern:** Refresh widget values from config when showing window

```go
func (sw *SettingsWindow) Show() {
    sw.refreshFromConfig()
    sw.window.Show()
    sw.window.CenterOnScreen()
}

func (sw *SettingsWindow) refreshFromConfig() {
    sw.enabledCheck.SetChecked(sw.cfg.Enabled)
    sw.modeSelect.SetSelected(sw.cfg.Behavior.Mode)
    // ...
}
```

**Reason:** Config might have changed externally (YAML file edited, reloaded, etc.)

### Dynamic Help Text

**Pattern:** Update help label on selection change

```go
modeHelp := widget.NewLabel("")
sw.modeSelect.OnChanged = func(mode string) {
    switch mode {
    case "popup":
        modeHelp.SetText("Show a confirmation popup...")
    case "auto":
        modeHelp.SetText("Automatically replace text...")
    case "hotkey":
        modeHelp.SetText("Replace text only when...")
    }
}
```

### Exclusions List Management

**Pattern:** Local slice edited, copied to config on save

```go
sw.exclusions = append([]string{}, cfg.ExcludedApps...) // Copy

// Add item
sw.exclusions = append(sw.exclusions, addEntry.Text)
sw.exclusionsList.Refresh()

// Remove item
sw.exclusions = append(sw.exclusions[:id], sw.exclusions[id+1:]...)
sw.exclusionsList.Refresh()

// Save
sw.cfg.ExcludedApps = append([]string{}, sw.exclusions...)
```

---

## Integration with Main Application

### Initialization

```go
settingsWindow = ui.NewSettingsWindow(a, cfg, onConfigChange)

tray.Setup(
    func(enabled bool) { cfg.Enabled = enabled },
    func() { settingsWindow.Show() },  // Settings callback
    func() { a.Quit() },
)
```

### Config Change Handler

```go
func onConfigChange(newCfg *config.Config) {
    log.Println("Config changed, reloading...")

    // Update global config reference
    cfg = newCfg

    // Update tray state
    tray.SetEnabled(cfg.Enabled)

    // Re-register hotkey if mode/key changed
    if cfg.Behavior.Mode == "hotkey" {
        // Unregister old hotkey
        if hotkeyHandler != nil {
            hotkeyHandler.Unregister()
        }

        // Register new hotkey
        hotkeyHandler, err = keyboard.NewHotkeyHandler(cfg.Behavior.Hotkey, hotkeyCallback)
        if err == nil {
            hotkeyHandler.Register()
        }
    } else if hotkeyHandler != nil {
        // Mode is not hotkey, unregister
        hotkeyHandler.Unregister()
        hotkeyHandler = nil
    }

    // Detector/buffer continue with new config
    log.Println("Config reload complete")
}
```

**No Restart Required:** All components adapt to new config values in real-time.

---

## Validation and Error Handling

### Input Validation

**Min Word Length:**
- Must be parseable as integer
- Must be positive
- Error: Show error dialog, remain on settings window

**Hotkey String:**
- No validation in UI (accepted as-is)
- Validated on registration attempt in main.go
- Invalid hotkey: Logs error, continues without hotkey

**Language Selection:**
- Constrained by dropdown (no invalid values)

### Save Errors

**Config.Save() Failure:**
- File write permission error
- Disk full
- Invalid path

**Handling:**
```go
if err := sw.cfg.Save(); err != nil {
    dialog.ShowError(err, sw.window)
    return  // Stay on window, don't hide
}
```

---

## Platform Considerations

### Cross-Platform Compatibility

**Fyne v2 Benefits:**
- Native look and feel on Windows, macOS, Linux
- Consistent behavior across platforms
- No platform-specific code required

**Platform Differences:**
- Window decorations: OS-native
- Font rendering: OS-native
- Keyboard shortcuts: Fyne handles (Ctrl vs. Cmd on macOS)

### Window Positioning

**Current:** Always centers on screen
**Reason:** Fyne v2 doesn't expose absolute window positioning API
**Future:** Platform-specific extensions could add this

---

## Accessibility

### Keyboard Navigation

**Tab Order:**
- Fyne handles automatic tab order
- Tab through all inputs
- Shift+Tab to reverse

**Enter/Esc:**
- Not currently mapped to Save/Cancel
- Future enhancement: Custom key handling

### Screen Readers

**Fyne Support:**
- Basic accessibility support
- Labels associated with controls
- Future: Improved ARIA-style annotations

### Visual Considerations

**Contrast:** Fyne default theme provides good contrast
**Scaling:** Respects OS-level scaling settings
**Font Size:** Could be made configurable (future)

---

## Future Enhancements

### Planned Features

1. **Advanced Exclusions:**
   - Pattern matching (wildcards, regex)
   - Process name vs. window title
   - Per-application settings override

2. **Statistics Display:**
   - Total corrections made
   - Most common mistakes
   - Accuracy over time

3. **Dictionary Management:**
   - Import/export dictionaries
   - Custom word lists
   - Per-language dictionary selection

4. **Theme Selection:**
   - Light/dark mode toggle
   - Custom color schemes
   - Font customization

5. **Backup/Restore:**
   - Export configuration
   - Import configuration
   - Reset to defaults button

6. **Hotkey Recorder:**
   - Visual hotkey capture widget
   - Validation of hotkey availability
   - Conflict detection

7. **Language Management:**
   - Add/remove language pairs
   - Reorder languages
   - Per-pair settings (confidence thresholds)

### UI Improvements

1. **Validation Feedback:**
   - Inline error messages (red text below input)
   - Disable Save button if invalid inputs
   - Visual indicators (color, icons)

2. **Tooltips:**
   - Hover help for all controls
   - Extended explanations
   - Keyboard shortcut hints

3. **Window Persistence:**
   - Remember window position (if Fyne adds support)
   - Remember selected tab
   - Restore on show

4. **Live Preview:**
   - Test hotkey registration without saving
   - Preview mode changes without applying
   - Undo/redo support

---

## Testing Guidelines

### Manual Testing Checklist

**General Tab:**
- [ ] Enable/disable toggle works
- [ ] Startup options toggle
- [ ] Card layout renders correctly

**Languages Tab:**
- [ ] Both dropdowns populated
- [ ] Can switch primary/secondary
- [ ] Help text displays

**Behavior Tab:**
- [ ] All 3 modes selectable
- [ ] Mode help text updates dynamically
- [ ] Timeout slider moves smoothly
- [ ] Timeout label updates in real-time
- [ ] Hotkey entry accepts input
- [ ] Min word length accepts numbers
- [ ] Dictionary checkbox toggles

**Exclusions Tab:**
- [ ] Add button appends to list
- [ ] Remove button (X) deletes items
- [ ] Empty entry doesn't add blank items
- [ ] List scrolls if many items

**About Tab:**
- [ ] Version displays correctly
- [ ] Hyperlinks clickable
- [ ] Opens browser on click

**Save/Cancel:**
- [ ] Save persists to YAML file
- [ ] Cancel discards changes
- [ ] Window hides after save/cancel
- [ ] Config reload callback invoked
- [ ] Error dialog shows on save failure

### Edge Cases

- [ ] Very long application names in exclusions
- [ ] Special characters in hotkey string
- [ ] Non-numeric min word length
- [ ] Rapid add/remove in exclusions
- [ ] Save with no changes (should succeed)
- [ ] Window close (X button) acts as cancel

---

## Troubleshooting

### Common Issues

**Issue: Settings don't persist after save**
- Cause: File write permissions, invalid path
- Solution: Check logs for error, verify YAML file writable

**Issue: Hotkey doesn't work after changing**
- Cause: Invalid hotkey string, already registered
- Solution: Check logs, try different hotkey

**Issue: Mode change has no effect**
- Cause: Config not reloaded, callback not invoked
- Solution: Verify `onChange` callback connected

**Issue: Window doesn't center**
- Cause: Multi-monitor, Fyne centering logic
- Solution: Expected behavior, no fix (Fyne limitation)

---

## Code Organization

### File Structure

```
ui/
└── settings.go       # Complete settings window implementation
```

**Lines of Code:** ~340
**Dependencies:**
- `fyne.io/fyne/v2`
- `fyne.io/fyne/v2/container`
- `fyne.io/fyne/v2/dialog`
- `fyne.io/fyne/v2/layout`
- `fyne.io/fyne/v2/widget`
- `github.com/johndolan615/wtfkey/desktop/config`

### Key Functions

- `NewSettingsWindow()` - Constructor
- `Show()` - Display window (with refresh)
- `Hide()` - Hide window
- `createContent()` - Build UI hierarchy
- `createGeneralTab()` - General tab content
- `createLanguagesTab()` - Languages tab content
- `createBehaviorTab()` - Behavior tab content
- `createExclusionsTab()` - Exclusions tab content
- `createAboutTab()` - About tab content
- `onSave()` - Save handler
- `refreshFromConfig()` - Reload widget values

---

## Summary

The Settings Window provides a complete, user-friendly configuration interface for WTFKey. Its tabbed organization, clear labeling, and live reload capability make it easy for users to customize behavior without editing YAML files or restarting the application.

**Key Strengths:**
- Comprehensive: All config options exposed
- User-friendly: Clear organization, help text
- Safe: Save/cancel pattern prevents accidental changes
- Responsive: Live reload, no restart required
- Cross-platform: Fyne v2 ensures consistency

**Future Direction:**
- More advanced features (statistics, themes)
- Better validation and feedback
- Improved accessibility
- Extended language management

The Settings Window fulfills GO-017 and provides a solid foundation for future configuration enhancements.

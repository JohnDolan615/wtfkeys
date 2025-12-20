# System Tray UI Specification

**Component:** System Tray (TrayManager)
**Implementation:** `/ui/tray.go`
**Framework:** Fyne v2
**Status:** Implemented (GO-015)
**Platform Support:** Windows, macOS, Linux

## Overview

The system tray provides a persistent, minimal UI for WTFKey that sits in the operating system's notification area. Users can quickly toggle the application on/off, access settings, and quit without needing a visible window.

## Design Philosophy

### Minimal & Non-Intrusive
- No main window required
- Lives entirely in system tray
- Always accessible but never in the way
- Small memory footprint

### Quick Access
- Single click to toggle enabled state
- Direct access to settings (future)
- Clean shutdown option

### State Visibility
- Menu clearly shows current state (Enabled/Disabled)
- Toggle action is immediate
- No confirmation dialogs for basic operations

## UI Components

### Tray Icon
- **Implementation:** Programmatic icon generation (GO-022)
- **Design:** Circular icon with white "W" letter
- **States:**
  - Enabled: Green background (#4CAF50 - Material Green 500)
  - Disabled: Gray background (#9E9E9E - Material Gray 500)
- **Size:** 64x64 generated, scaled by OS
- **Format:** PNG encoded at runtime, no external files

### Menu Structure

```
WTFKey
├── [Enabled/Disabled]    (Toggle item, dynamic label)
├── ───────────────       (Separator)
├── Settings...           (Opens configuration UI - placeholder)
├── ───────────────       (Separator)
└── Quit                  (Exit application)
```

### Menu Item Details

#### 1. Toggle State (Enabled/Disabled)
**Current Label:** "Enabled" or "Disabled"
**Behavior:**
- Clicking toggles the application enabled state
- Label updates immediately after click
- Callback to main application updates `cfg.Enabled`
- Logs state change

**Visual States:**
- When enabled: Shows "Enabled"
- When disabled: Shows "Disabled"

**Future Considerations:**
- Checkmark indicator instead of text
- Keyboard shortcut (e.g., Ctrl+E)
- Tooltip showing current mode (auto/hotkey)

#### 2. Settings Menu Item
**Label:** "Settings..."
**Behavior:**
- Currently: Logs "Settings clicked (not implemented yet)"
- Future: Opens settings window (see Settings UI spec)

**Planned Settings Window:**
- Configuration editor
- Layout management
- Hotkey customization
- Dictionary selection
- Detection threshold tuning

#### 3. Quit Menu Item
**Label:** "Quit"
**Behavior:**
- Triggers `app.Quit()`
- Initiates graceful shutdown sequence
- Cleanup happens in main's defer statements

**Shutdown Sequence:**
1. User clicks Quit
2. `onQuit` callback invoked
3. `app.Quit()` called
4. Main goroutine unblocks from `app.Run()`
5. Defer statements execute:
   - `hook.Stop()`
   - `hotkeyHandler.Unregister()`
6. Application exits

## Technical Implementation

### TrayManager Structure

```go
type TrayManager struct {
    app        fyne.App      // Fyne application instance
    enabled    bool          // Current enabled state
    onToggle   func(bool)    // Callback for state changes
    onSettings func()        // Callback for settings click
    onQuit     func()        // Callback for quit action
}
```

### State Management

**Internal State:**
- `enabled` boolean tracks current state
- Defaults to `true` on initialization
- Updated on every toggle action

**State Synchronization:**
- Internal state updates first
- Callback invoked with new state
- Menu refreshed to show new label
- Main application's `cfg.Enabled` updated via callback

**State Query:**
- `IsEnabled()` method provides read-only access
- `SetEnabled(bool)` allows programmatic control

### Menu Update Logic

The `updateMenu()` method rebuilds the entire menu on each state change:

1. Determine status text based on `enabled` flag
2. Create new menu with current state
3. Set menu on desktop app
4. Previous menu automatically replaced

**Performance Note:** Menu rebuilding is lightweight and imperceptible to users.

### Callback Architecture

The three callbacks provide clean separation between UI and business logic:

**onToggle(enabled bool):**
- Called when user toggles state
- Passes new state to main application
- Main app updates `cfg.Enabled`
- Main app logs state change

**onSettings():**
- Called when user clicks Settings
- Currently just logs action
- Future: Open settings window

**onQuit():**
- Called when user clicks Quit
- Main app calls `app.Quit()`
- Triggers shutdown sequence

## Platform Behavior

### Windows
- Icon appears in system tray (bottom-right taskbar area)
- Right-click or left-click shows menu
- Standard Windows tray behavior

### macOS
- Icon appears in menu bar (top-right)
- Click shows menu
- Follows macOS menu bar conventions

### Linux
- Icon location depends on desktop environment:
  - GNOME: Top bar or extensions
  - KDE: System tray
  - XFCE: Notification area
- Behavior varies by DE

## User Interactions

### Toggling Application

**Flow:**
1. User clicks tray icon
2. Menu appears showing current state
3. User clicks "Enabled" or "Disabled"
4. State flips immediately
5. Menu closes
6. User clicks icon again to verify (optional)
7. Menu shows updated state

**Feedback:**
- Visual: Label changes in menu
- Logs: Console shows "WTFKey enabled" or "WTFKey disabled"
- No toast notifications (minimalist approach)

### Accessing Settings

**Current Flow:**
1. User clicks tray icon
2. User clicks "Settings..."
3. Console logs action
4. Menu closes

**Future Flow:**
1. User clicks tray icon
2. User clicks "Settings..."
3. Settings window opens
4. User edits configuration
5. Changes saved/applied
6. Window closes

### Quitting Application

**Flow:**
1. User clicks tray icon
2. User clicks "Quit"
3. Application logs shutdown
4. Tray icon disappears
5. Process exits cleanly

## Integration with Main Application

### Initialization in main.go

```go
// Create tray manager
tray := ui.NewTrayManager(a)

// Setup callbacks
tray.Setup(
    func(enabled bool) {
        cfg.Enabled = enabled
        log.Printf("WTFKey %s", map[bool]string{
            true: "enabled",
            false: "disabled"
        }[enabled])
    },
    func() {
        log.Println("Settings clicked (not implemented yet)")
    },
    func() {
        log.Println("Quit requested")
        a.Quit()
    },
)
```

### Runtime Behavior

The tray manager:
- Initializes before keyboard hook starts
- Runs in Fyne's main event loop (`app.Run()`)
- Responds to user interactions asynchronously
- Remains responsive even if keyboard processing is busy

### State Consistency

**Challenge:** Multiple components need `enabled` state
- Config struct has `cfg.Enabled`
- TrayManager has internal `enabled`
- Word callback checks `cfg.Enabled`

**Solution:** TrayManager callback updates `cfg.Enabled`
- Single source of truth: `cfg.Enabled`
- Tray's internal state for UI only
- Callback ensures synchronization

## Implemented Features (Phase 2)

### Dynamic Tray Icons (GO-022)
- ✅ Custom programmatic icon generation
- ✅ Circular design with "W" letter
- ✅ Visual difference for enabled/disabled states
- ✅ Material Design color palette (green/gray)
- ✅ No external file dependencies
- ✅ Cross-platform compatibility

### System Notifications (GO-023)
- ✅ Status change notifications (enabled/disabled)
- ✅ Fyne notification API integration
- ✅ Configurable via UI.ShowNotifications setting
- ✅ Cross-platform notification support
- ✅ Replacement notifications (implemented, pending integration)

## Future Enhancements

### Icon Improvements
- Animated icon during active correction
- Multiple icon sizes for optimal rendering
- User-customizable icon colors/themes
- Badge showing correction count

### Rich Notifications
- Statistics pop-up (words corrected today)
- Layout detection notifications
- Error alerts for hook failures
- Click-to-action handlers
- Rich content with icons

### Context Menu Additions
- Statistics submenu
- Quick layout switch
- Recent corrections list
- Pause for X minutes option

### Keyboard Shortcuts
- Global hotkey to toggle from anywhere
- Menu access keys (Alt+Q for Quit, etc.)
- Integration with existing hotkey system

### Status Indicators
- Badge showing correction count
- Tooltip with mode and status
- Hover preview of current settings

### Multi-Monitor Support
- Respect per-monitor DPI settings
- Proper scaling on high-DPI displays
- Consistent appearance across monitors

## Accessibility Considerations

### Current State
- Basic keyboard navigation via Fyne
- Screen reader support through OS tray APIs
- Standard menu interaction patterns

### Future Improvements
- Keyboard-only operation
- High contrast icon options
- Configurable notification verbosity
- Voice feedback for state changes

## Testing Recommendations

### Manual Testing
1. **State Toggle:**
   - Verify label changes on toggle
   - Confirm callback invoked
   - Check `cfg.Enabled` updates
   - Test rapid toggling (no race conditions)

2. **Menu Items:**
   - All items clickable
   - Settings logs appropriately
   - Quit exits cleanly
   - No crashes on menu interactions

3. **Platform Behavior:**
   - Icon appears on tray
   - Menu positioned correctly
   - Standard platform interactions work
   - No visual glitches

4. **Integration:**
   - Tray toggle affects word processing
   - Enabled state persists during session
   - No interference with keyboard hook
   - Clean shutdown on quit

### Automated Testing
Currently not implemented. Future considerations:
- Fyne test package for UI testing
- Mock callbacks for state verification
- Integration tests with full app lifecycle

## Known Issues & Limitations

1. ~~**No Custom Icon:**~~ ✅ Fixed in GO-022 - Programmatic icon generation
2. ~~**No Visual State:**~~ ✅ Fixed in GO-022 - Green/gray color-coded icons
3. ~~**Settings Placeholder:**~~ ✅ Fixed in GO-017 - Full settings window
4. ~~**No Notifications:**~~ ✅ Fixed in GO-023 - System notification support
5. **No Tooltips:** No hover information on tray icon
6. **Single Instance:** No check for already-running instance

## Dependencies

### Direct Dependencies
- `fyne.io/fyne/v2` - Core UI framework
- `fyne.io/fyne/v2/driver/desktop` - Desktop-specific APIs

### Transitive Dependencies (via Fyne)
- `fyne.io/systray` - Native system tray support
- Platform-specific tray implementations
- Icon/image rendering libraries

## Code Organization

**Single File:** `/ui/tray.go` (68 lines)

**Public API:**
- `NewTrayManager(app fyne.App) *TrayManager`
- `Setup(onToggle, onSettings, onQuit)`
- `SetEnabled(enabled bool)`
- `IsEnabled() bool`

**Private Methods:**
- `updateMenu(desk desktop.App)` - Menu reconstruction

**Design Rationale:**
- Simple component, single file sufficient
- Clear API for main application
- Internal complexity hidden
- Easy to test and modify

## Conclusion

The system tray UI provides a clean, minimal interface for WTFKey that aligns with desktop application conventions. While basic in Phase 1, the architecture supports rich enhancements in future phases without breaking existing functionality.

The callback-based design ensures loose coupling between UI and business logic, making the application maintainable and testable. Platform support through Fyne v2 delivers consistent behavior across Windows, macOS, and Linux with minimal platform-specific code.

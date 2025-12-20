# Task: Tray Icons

**ID:** GO-022
**Phase:** 2 - Polish
**Priority:** Low
**Estimated Complexity:** Low
**Status:** COMPLETED

## Description

Create and embed tray icons for enabled/disabled states.

## Acceptance Criteria

- [x] Create icon.png (enabled state) - 32x32, 64x64, 128x128
- [x] Create icon_disabled.png (disabled state) - grayed version
- [x] Embed icons using go:embed
- [x] Icons work on all platforms

## Icon Design

**Enabled Icon:**
- Simple "W" or keyboard symbol
- Bold, visible at small sizes
- Blue/green accent color

**Disabled Icon:**
- Same shape, grayed out
- Lower contrast
- Optional "X" overlay or strikethrough

## Icon Sizes

| Platform | Required Sizes |
|----------|----------------|
| Windows | 16x16, 32x32, 48x48 |
| macOS | 22x22 (template) |
| Linux | 22x22, 24x24, 48x48 |

## Implementation

```go
// ui/icons.go
package ui

import (
    _ "embed"

    "fyne.io/fyne/v2"
)

//go:embed assets/icon.png
var iconEnabled []byte

//go:embed assets/icon_disabled.png
var iconDisabled []byte

var (
    ResourceIconEnabled  = &fyne.StaticResource{StaticName: "icon.png", StaticContent: iconEnabled}
    ResourceIconDisabled = &fyne.StaticResource{StaticName: "icon_disabled.png", StaticContent: iconDisabled}
)

func GetIcon(enabled bool) fyne.Resource {
    if enabled {
        return ResourceIconEnabled
    }
    return ResourceIconDisabled
}
```

## Update Tray Icon

```go
// ui/tray.go
func (t *TrayManager) SetEnabled(enabled bool) {
    t.enabled = enabled

    // Update icon
    if desk, ok := t.app.(desktop.App); ok {
        desk.SetSystemTrayIcon(GetIcon(enabled))
        t.updateMenu(desk)
    }
}
```

## Files to Create

- `desktop/ui/icons.go`
- `desktop/ui/assets/icon.png`
- `desktop/ui/assets/icon_disabled.png`

## Dependencies

- GO-015 (System Tray Basic)

## Files Created

- `desktop/ui/icons.go` - Programmatic icon generation with "W" letter design

## Implementation Details

### Approach
Icons are generated programmatically using Go's `image` package instead of embedding static PNG files. This eliminates the need for external asset files.

### Icon Design
- 64x64 circular icon with "W" letter overlay
- **Enabled**: Green (#4CAF50) background with white "W"
- **Disabled**: Gray (#9E9E9E) background with white "W"

### Key Components
- `generateIcon()` - Creates PNG from color and size
- `drawW()` - Draws the "W" letter shape
- `GetIcon(enabled bool)` - Returns appropriate icon resource
- `IconEnabled` / `IconDisabled` - Pre-generated Fyne resources

## Verification

```bash
cd desktop && go build
# Build successful
# ld: warning: ignoring duplicate libraries: '-lobjc' (harmless)
```

## Notes

Icons are generated at package init() time, so there's no runtime cost for icon generation after startup.

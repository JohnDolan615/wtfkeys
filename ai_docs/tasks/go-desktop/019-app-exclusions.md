# Task: Application Exclusions

**ID:** GO-019
**Phase:** 2 - Polish
**Priority:** Medium
**Estimated Complexity:** Medium
**Status:** COMPLETED

## Description

Implement logic to detect current focused application and skip processing for excluded apps.

## Acceptance Criteria

- [x] Detect foreground application name/process
- [x] Check against exclusion list from config
- [x] Skip layout detection for excluded apps
- [x] Default exclusions: VSCode, IntelliJ, Terminal, iTerm, cmd, PowerShell
- [x] Settings UI to add/remove exclusions (already existed from GO-017)

## Default Exclusions

```yaml
excluded_apps:
  - "Code.exe"           # VSCode Windows
  - "Code"               # VSCode macOS
  - "idea64.exe"         # IntelliJ Windows
  - "idea"               # IntelliJ macOS
  - "Terminal.app"       # macOS Terminal
  - "iTerm.app"          # iTerm2
  - "WindowsTerminal.exe"
  - "cmd.exe"
  - "powershell.exe"
  - "pwsh.exe"
```

## Implementation

```go
// keyboard/foreground.go
package keyboard

// GetForegroundApp returns the name of currently focused application
func GetForegroundApp() string {
    return getForegroundAppPlatform()
}
```

```go
//go:build windows

// keyboard/foreground_windows.go
package keyboard

import (
    "path/filepath"
    "syscall"
    "unsafe"

    "golang.org/x/sys/windows"
)

var (
    procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
    procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
)

func getForegroundAppPlatform() string {
    hwnd, _, _ := procGetForegroundWindow.Call()
    if hwnd == 0 {
        return ""
    }

    var pid uint32
    procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))

    // Open process and get executable name
    handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
    if err != nil {
        return ""
    }
    defer windows.CloseHandle(handle)

    var buf [260]uint16
    size := uint32(len(buf))
    windows.QueryFullProcessImageName(handle, 0, &buf[0], &size)

    fullPath := syscall.UTF16ToString(buf[:size])
    return filepath.Base(fullPath)
}
```

## Exclusion Checker

```go
// switcher/exclusions.go
package switcher

import "strings"

type ExclusionChecker struct {
    apps []string
}

func NewExclusionChecker(apps []string) *ExclusionChecker {
    // Normalize to lowercase
    normalized := make([]string, len(apps))
    for i, a := range apps {
        normalized[i] = strings.ToLower(a)
    }
    return &ExclusionChecker{apps: normalized}
}

func (e *ExclusionChecker) IsExcluded(appName string) bool {
    lower := strings.ToLower(appName)
    for _, excluded := range e.apps {
        if strings.Contains(lower, excluded) || lower == excluded {
            return true
        }
    }
    return false
}
```

## Files to Create

- `desktop/keyboard/foreground.go`
- `desktop/keyboard/foreground_windows.go`
- `desktop/keyboard/foreground_darwin.go`
- `desktop/keyboard/foreground_linux.go`
- `desktop/switcher/exclusions.go`

## Dependencies

- GO-016 (Main Integration) - COMPLETED
- GO-017 (Settings Window) - COMPLETED (provides exclusion UI)

## Files Created

- `desktop/keyboard/foreground.go` - Platform-agnostic interface
- `desktop/keyboard/foreground_windows.go` - Windows implementation
- `desktop/keyboard/foreground_darwin.go` - macOS stub
- `desktop/keyboard/foreground_linux.go` - Linux stub
- `desktop/switcher/exclusions.go` - ExclusionChecker with thread-safe map

## Files Modified

- `desktop/main.go` - Added foregroundDetector and exclusionChecker, exclusion check in buffer callback
- `desktop/config/defaults.go` - Expanded default exclusions list

## Completion Summary

Successfully implemented app exclusions with:

1. **ForegroundDetector Interface**: Platform-abstracted active app detection
2. **Windows Implementation**:
   - Uses `GetForegroundWindow` to get active window handle
   - Uses `GetWindowThreadProcessId` to get process ID
   - Uses `OpenProcess` + `QueryFullProcessImageName` to get executable path
   - Returns just the filename via `filepath.Base`
3. **ExclusionChecker**:
   - Thread-safe with `sync.RWMutex`
   - Case-insensitive matching using map for O(1) lookup
   - `Update()` method for live config changes
4. **Main Integration**:
   - Exclusion check at start of buffer callback
   - Updates exclusion list when config changes

### Platform Support

- **Windows**: Full implementation using Windows API
- **macOS/Linux**: Stub implementations (returns empty string, exclusions won't work yet)

## Verification

```bash
cd desktop && go build
# Build successful

go test ./...
# All tests pass
```

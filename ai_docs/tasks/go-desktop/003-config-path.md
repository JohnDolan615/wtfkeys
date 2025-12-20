# Task: Config Path Resolution

**ID:** GO-003
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** Low
**Status:** COMPLETED

## Description

Implement OS-specific config file path resolution.

## Acceptance Criteria

- [x] `Path()` function returns correct path per OS
- [x] Windows: `%APPDATA%\WTFKey\config.yaml`
- [x] macOS: `~/Library/Application Support/WTFKey/config.yaml`
- [x] Linux: `~/.config/wtfkey/config.yaml`

## Implementation

```go
// config/path.go
package config

import (
    "os"
    "path/filepath"
    "runtime"
)

func Path() string {
    switch runtime.GOOS {
    case "windows":
        return filepath.Join(os.Getenv("APPDATA"), "WTFKey", "config.yaml")
    case "darwin":
        home, _ := os.UserHomeDir()
        return filepath.Join(home, "Library", "Application Support", "WTFKey", "config.yaml")
    default: // linux
        home, _ := os.UserHomeDir()
        return filepath.Join(home, ".config", "wtfkey", "config.yaml")
    }
}

func Dir() string {
    return filepath.Dir(Path())
}
```

## Files to Create/Modify

- `desktop/config/path.go`

## Dependencies

- GO-002 (Config Schema)

## Notes

Use `runtime.GOOS` build-time constant for OS detection.

## Completion Summary

Successfully implemented platform-specific config path resolution with two exported functions:
- `Path()` - Returns the full path to `config.yaml` based on the current OS
- `Dir()` - Returns the config directory path (convenience wrapper)

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/config/path.go`

## Verification

Build verification completed successfully:
```bash
cd desktop && go build
```

No compilation errors. Path resolution functions are ready for use in config loading.

## Next Steps

- GO-004: Implement YAML loading and saving functionality

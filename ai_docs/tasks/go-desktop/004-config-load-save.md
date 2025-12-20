# Task: Config Load/Save

**ID:** GO-004
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** Low
**Status:** COMPLETED

## Description

Implement loading and saving configuration from/to YAML file.

## Acceptance Criteria

- [x] `Load()` reads config from file
- [x] Returns default config if file doesn't exist
- [x] `Save()` writes config to file
- [x] Creates parent directories if needed
- [x] Add dependency: `gopkg.in/yaml.v3`

## Implementation

```go
// config/load.go
package config

import (
    "os"
    "path/filepath"

    "gopkg.in/yaml.v3"
)

func Load() (*Config, error) {
    data, err := os.ReadFile(Path())
    if err != nil {
        if os.IsNotExist(err) {
            return Default(), nil
        }
        return nil, err
    }

    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }
    return &cfg, nil
}

func (c *Config) Save() error {
    data, err := yaml.Marshal(c)
    if err != nil {
        return err
    }

    dir := filepath.Dir(Path())
    if err := os.MkdirAll(dir, 0755); err != nil {
        return err
    }

    return os.WriteFile(Path(), data, 0644)
}
```

## Commands

```bash
cd desktop
go get gopkg.in/yaml.v3
```

## Files to Create/Modify

- `desktop/config/load.go`
- `desktop/go.mod` (add yaml dependency)

## Dependencies

- GO-003 (Config Path) - COMPLETED

## Completion Summary

Successfully implemented YAML-based config loading and saving with two functions:
- `Load()` - Reads config from `Path()`, returns pointer to default config if file doesn't exist
- `Save()` - Method on `*Config` that marshals to YAML and writes to file, creating directories as needed

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/config/load.go`

## Files Modified

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/go.mod` - Added `gopkg.in/yaml.v3 v3.0.1`
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/go.sum` - Created with yaml.v3 checksums

## Verification

Build verification completed successfully:
```bash
cd desktop && go build
```

No compilation errors. Config load/save functionality is ready for use.

## Next Steps

- GO-005: Implement logging system

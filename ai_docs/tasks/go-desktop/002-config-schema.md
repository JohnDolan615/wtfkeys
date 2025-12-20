# Task: Config Schema Definition

**ID:** GO-002
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** Low
**Status:** COMPLETED

## Description

Define the configuration data structure and default values.

## Acceptance Criteria

- [x] Create `config/config.go` with Config struct
- [x] Define all config fields with YAML tags
- [x] Create `config/defaults.go` with Default() function
- [x] Config struct matches PRD schema

## Completion Summary

Successfully implemented configuration schema with all required structs and default values. The implementation matches the PRD specification and provides a clean, type-safe configuration interface.

## Config Schema

```yaml
version: 1
enabled: true
languages:
  primary: "ru"
  secondary: "en"
  additional_pairs: []
behavior:
  mode: "popup"  # popup | hotkey | auto
  popup_timeout_ms: 3000
  hotkey: "Ctrl+Shift+S"
detection:
  min_word_length: 3
  use_dictionary: true
excluded_apps:
  - "Code.exe"
  - "idea64.exe"
  - "Terminal.app"
ui:
  start_minimized: true
  show_notifications: true
```

## Implementation

```go
// config/config.go
package config

type Config struct {
    Version      int          `yaml:"version"`
    Enabled      bool         `yaml:"enabled"`
    Languages    Languages    `yaml:"languages"`
    Behavior     Behavior     `yaml:"behavior"`
    Detection    Detection    `yaml:"detection"`
    ExcludedApps []string     `yaml:"excluded_apps"`
    UI           UIConfig     `yaml:"ui"`
}

type Languages struct {
    Primary    string   `yaml:"primary"`
    Secondary  string   `yaml:"secondary"`
    Additional []string `yaml:"additional_pairs"`
}

type Behavior struct {
    Mode           string `yaml:"mode"`
    PopupTimeoutMs int    `yaml:"popup_timeout_ms"`
    Hotkey         string `yaml:"hotkey"`
}

type Detection struct {
    MinWordLength int  `yaml:"min_word_length"`
    UseDictionary bool `yaml:"use_dictionary"`
}

type UIConfig struct {
    StartMinimized    bool `yaml:"start_minimized"`
    ShowNotifications bool `yaml:"show_notifications"`
}
```

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/config/config.go` - Main configuration structs
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/config/defaults.go` - Default configuration factory function

## Implementation Details

### config.go

Defines five main structs with complete YAML serialization tags:

1. **Config** - Root configuration structure containing all settings
2. **Languages** - Language pair configuration (primary, secondary, additional)
3. **Behavior** - Application behavior settings (mode, timeout, hotkey)
4. **Detection** - Wrong-layout detection parameters (min word length, dictionary usage)
5. **UIConfig** - User interface preferences (start minimized, show notifications)

All structs use lowercase YAML tags with underscores following YAML conventions (e.g., `popup_timeout_ms`, `excluded_apps`).

### defaults.go

Provides a `Default()` function that returns a sensible default configuration:
- Version: 1
- Enabled: true
- Languages: Russian (primary) / English (secondary)
- Behavior: Popup mode with 3000ms timeout, Ctrl+Shift+S hotkey
- Detection: Minimum 3 characters, dictionary enabled
- Excluded Apps: Code.exe, idea64.exe, Terminal.app (common IDEs)
- UI: Start minimized with notifications enabled

## Verification

Build verification completed successfully:
```bash
cd desktop && go build
```

No compilation errors. Configuration package is ready for use in loader and application initialization.

## Dependencies

- GO-001 (Project Setup) - COMPLETED

## Next Steps

- GO-003: Implement platform-specific config paths
- GO-004: Implement YAML loading and saving functionality

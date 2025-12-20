# WTFKey Desktop Application - Architecture

**Version:** 1.0
**Last Updated:** 2025-12-19
**Status:** Initial Setup Complete

---

## Overview

WTFKey Desktop is a cross-platform keyboard layout detection and correction utility built in Go. The application runs as a background service with system tray integration, monitoring keyboard input to detect when text is typed in the wrong layout and providing intelligent correction suggestions.

### Purpose

Automatically detect and correct text typed in the wrong keyboard layout (e.g., typing "ghbdtn" in English layout when Russian layout was intended, producing "привет").

### Design Principles

- **Minimal footprint:** Target <15MB binary size, <30MB memory usage
- **Low latency:** <10ms input processing delay
- **Cross-platform:** Support Windows, macOS, and Linux
- **Privacy-first:** Zero telemetry, all processing happens locally
- **Source-available:** PolyForm Noncommercial 1.0.0 license

---

## Technology Stack

| Component | Technology | Version |
|-----------|------------|---------|
| **Language** | Go | 1.25.5+ |
| **GUI Framework** | Fyne | v2 (planned) |
| **Config Format** | YAML | gopkg.in/yaml.v3 |
| **Build Tool** | GoReleaser | Latest |
| **Platform APIs** | Native OS hooks | Per-platform |

### Platform-Specific Technologies

| Platform | Keyboard Hook API | GUI Integration |
|----------|------------------|-----------------|
| **Windows** | SetWindowsHookEx (WH_KEYBOARD_LL) | Native system tray |
| **macOS** | CGEventTap (requires Accessibility) | Native menu bar |
| **Linux** | X11 XRecord or /dev/input | XDG system tray |

---

## Module Organization

The application follows a modular architecture with clear separation of concerns:

```
desktop/
├── main.go                    # Application entry point
├── go.mod                     # Go module definition
├── config/                    # Configuration management
├── keyboard/                  # Platform-specific keyboard hooks
├── switcher/                  # Layout detection and conversion logic
├── dictionary/                # Word dictionary loading and checking
├── ui/                        # User interface (Fyne-based)
├── assets/                    # Static resources
│   └── dictionaries/          # Language word lists
└── layouts/                   # Keyboard layout mappings
```

### Module Responsibilities

#### `config/`
- Load and parse YAML configuration files
- Manage user preferences and settings
- Provide default configuration values
- Handle platform-specific config paths
- Watch for configuration changes

**Platform-specific config locations:**
- Windows: `%APPDATA%\WTFKey\config.yaml`
- macOS: `~/Library/Application Support/WTFKey/config.yaml`
- Linux: `~/.config/wtfkey/config.yaml`

#### `keyboard/`
- Define common keyboard hook interface
- Implement platform-specific hooks (hook_windows.go, hook_darwin.go, hook_linux.go)
- Capture keyboard input system-wide
- Maintain input buffer for word detection
- Filter input by excluded applications

#### `switcher/`
- Detect when text is typed in wrong layout
- Convert text between keyboard layouts
- Coordinate text replacement operations
- Interface with dictionary for validation

#### `dictionary/`
- Load word dictionaries from assets
- Provide fast word lookup (hash maps)
- Support multiple languages
- Handle dictionary updates

#### `ui/`
- System tray icon and menu
- Popup notifications for corrections
- Settings window (Fyne-based)
- Application enable/disable controls

#### `assets/`
- Static resources embedded in binary
- Dictionary files (ru_common.txt, en_common.txt)
- Application icons (enabled/disabled states)

#### `layouts/`
- Keyboard layout mapping files (YAML)
- Character-to-character mappings between layouts
- Support for multiple language pairs

---

## Application Architecture

### High-Level Flow

```
┌─────────────────────────────────────────────────────────────┐
│                         User Types                          │
└───────────────────────────┬─────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                   Keyboard Hook (OS API)                    │
│            Windows: SetWindowsHookEx                        │
│            macOS: CGEventTap                                │
│            Linux: X11 XRecord                               │
└───────────────────────────┬─────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                      Input Buffer                           │
│              Track typed characters/words                   │
└───────────────────────────┬─────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                    Wrong Layout Detector                    │
│              Check if word is in wrong layout               │
└───────────────────────────┬─────────────────────────────────┘
                            │
                    ┌───────┴───────┐
                    │               │
                    ▼               ▼
                Not Wrong       Wrong Layout
                    │               │
                    │               ▼
                    │   ┌─────────────────────────┐
                    │   │   Layout Converter      │
                    │   │   Convert to correct    │
                    │   │   layout characters     │
                    │   └───────────┬─────────────┘
                    │               │
                    │               ▼
                    │   ┌─────────────────────────┐
                    │   │   UI Popup/Notification │
                    │   │   Show suggestion       │
                    │   └───────────┬─────────────┘
                    │               │
                    │       ┌───────┴────────┐
                    │       │                │
                    │       ▼                ▼
                    │   User Accepts    User Ignores
                    │       │                │
                    │       ▼                │
                    │   ┌─────────────────┐  │
                    │   │ Text Replacer   │  │
                    │   │ Backspace + Type│  │
                    │   └─────────────────┘  │
                    │                        │
                    └────────────────────────┘
                                │
                                ▼
                        Continue Monitoring
```

### Component Interaction

1. **Initialization Phase**
   - Load configuration from YAML
   - Initialize platform-specific keyboard hook
   - Load language dictionaries into memory
   - Setup system tray UI
   - Start background monitoring

2. **Runtime Phase**
   - Keyboard hook captures all keystrokes
   - Input buffer accumulates characters
   - On word boundaries (space, enter, punctuation):
     - Check if current application is excluded
     - Detect if word is in wrong layout
     - If wrong, convert and show suggestion
   - User interaction triggers replacement or dismissal

3. **Configuration Phase**
   - User opens settings from tray
   - Modify preferences in Fyne UI
   - Save to config.yaml
   - Apply changes without restart

---

## Build System

### Module Definition

```go
module github.com/johndolan615/wtfkey/desktop

go 1.25.5
```

### Build Targets

| OS | Architecture | Binary Name | Output |
|----|--------------|-------------|--------|
| Windows | amd64, arm64 | wtfkey.exe | Standalone executable |
| macOS | amd64, arm64 | wtfkey | .app bundle (future) |
| Linux | amd64, arm64 | wtfkey | Standalone binary |

### Build Commands

```bash
# Development build
go build -o wtfkey

# Production build with version
go build -ldflags "-s -w -X main.version=1.0.0" -o wtfkey

# Cross-compile for Windows from macOS/Linux
GOOS=windows GOARCH=amd64 go build -o wtfkey.exe

# Release build (via GoReleaser)
goreleaser release --clean
```

---

## Performance Targets

| Metric | Target | Critical Path |
|--------|--------|---------------|
| Binary size | <15MB | Build optimization, minimal dependencies |
| Memory usage | <30MB | Efficient dictionary storage, bounded buffers |
| CPU idle | <1% | Event-driven architecture, avoid polling |
| Input latency | <10ms | Minimal processing in hook callback |
| Detection accuracy | >95% | Quality dictionaries, smart algorithms |

---

## Security Considerations

### Permissions Required

| Platform | Permission | Justification |
|----------|-----------|---------------|
| **Windows** | Low-level keyboard hook | Required for system-wide key capture |
| **macOS** | Accessibility access | Required for CGEventTap API |
| **Linux** | X11 display access | Required for XRecord extension |

### Privacy Design

- **No network access:** All processing happens locally
- **No telemetry:** Zero data collection
- **No logging:** No keystroke logging to disk
- **Memory-only buffers:** Input buffers cleared on replacement
- **Configurable exclusions:** Sensitive apps can be excluded

---

## Integration Points

### Rails Site Integration

The desktop application integrates with the Rails landing site in these ways:

1. **Download Links:** GitHub Releases provide binaries linked from wtfkey.com
2. **Version Checking:** (Future) Desktop can query site API for updates
3. **Download Statistics:** Site tracks downloads per platform
4. **Changelog:** Releases on site mirror GitHub releases

### Future Integrations

- **Auto-update mechanism:** Check for new versions
- **Dictionary updates:** Download updated word lists
- **User-contributed layouts:** Share custom keyboard mappings
- **Crash reporting:** (Optional, opt-in) Anonymous crash reports

---

## Development Workflow

### Local Development

1. Clone repository: `git clone github.com/johndolan615/wtfkey`
2. Navigate to desktop: `cd desktop/`
3. Install dependencies: `go mod download`
4. Run application: `go run .`
5. Build binary: `go build`

### Testing Strategy

- **Unit tests:** Test individual packages (detector, converter, dictionary)
- **Integration tests:** Test component interactions
- **Platform tests:** Test keyboard hooks on each OS
- **Manual testing:** Real-world usage scenarios

### Continuous Integration

- **GitHub Actions:** Automated builds on push
- **Cross-platform builds:** Test on Windows, macOS, Linux
- **Security scanning:** Go vulnerability checks
- **Linting:** golangci-lint for code quality

---

## Deployment Strategy

### Release Process

1. Update version in `main.go`
2. Tag release: `git tag v1.0.0`
3. Push tag: `git push --tags`
4. GoReleaser builds all platforms
5. Binaries uploaded to GitHub Releases
6. Rails site updated with new version

### Distribution Channels

- **GitHub Releases:** Primary distribution (free hosting)
- **WTFKey.com:** Landing page with download links
- **Future:** Package managers (Homebrew, Chocolatey, Snap)

---

## Technical Constraints

### Platform Limitations

**Windows:**
- Requires administrator privileges for global hooks (optional)
- UAC may prompt for elevated access

**macOS:**
- Requires Accessibility permission grant
- App must be signed for Gatekeeper (future)
- Notarization required for distribution (future)

**Linux:**
- X11 required (Wayland support future)
- Desktop environment variations
- Permission model varies by distro

### Language Support

**Phase 1 (MVP):**
- Russian ↔ English only
- QWERTY keyboard layouts

**Future Phases:**
- Additional language pairs (configurable)
- Custom keyboard layouts
- User-contributed mappings

---

## Error Handling

### Recovery Strategies

| Error Type | Strategy |
|------------|----------|
| Config load failure | Use defaults, create new config |
| Dictionary load failure | Warn user, disable detection |
| Hook initialization failure | Alert user, explain permissions |
| UI initialization failure | Fall back to headless mode |

### Logging

- **Development:** Verbose logging to stdout
- **Production:** Minimal logging to system log
- **User-facing:** Status messages in UI
- **Debug mode:** Configurable verbose logging

---

## Future Architecture Considerations

### Planned Enhancements

1. **Plugin System:** Allow third-party dictionaries and layouts
2. **Cloud Sync:** Sync settings across devices (opt-in)
3. **Machine Learning:** Improve detection with usage patterns
4. **Multi-language:** Support simultaneous multiple language pairs
5. **Smart Suggestions:** Context-aware corrections

### Scalability

The application is designed for single-user desktop use. No scalability concerns beyond:
- Dictionary size (currently 10k words per language)
- Configuration complexity (future multi-language support)
- UI responsiveness (Fyne performance)

---

## References

- **Product Requirements:** `/ai_docs/business/PRD.MD`
- **Task Breakdown:** `/ai_docs/tasks/go-desktop/`
- **Setup Guide:** `/ai_docs/development/go-desktop-setup.md`
- **Module Reference:** `/ai_docs/development/go-desktop-modules.md`
- **Repository:** github.com/johndolan615/wtfkey

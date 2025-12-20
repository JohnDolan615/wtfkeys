# WTFKey Desktop

Cross-platform desktop application for automatic keyboard layout switching.

## Requirements

- Go 1.22+
- CGO enabled (for keyboard hooks)

## Building

```bash
go build -o wtfkey
```

### Cross-compilation

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o wtfkey-linux

# macOS
GOOS=darwin GOARCH=amd64 go build -o wtfkey-darwin

# Windows
GOOS=windows GOARCH=amd64 go build -o wtfkey.exe
```

## Running

```bash
./wtfkey
```

The application runs in the system tray.

## Configuration

See main [README](../README.md#configuration) for config file locations.

## Architecture

- `main.go` - Application entry point and event loop
- `config/` - Configuration loading and defaults
- `keyboard/` - Platform-specific keyboard hooks
- `switcher/` - Layout detection and text replacement
- `ui/` - System tray and popup windows (Fyne)

## License

[PolyForm Noncommercial 1.0.0](../LICENSE)

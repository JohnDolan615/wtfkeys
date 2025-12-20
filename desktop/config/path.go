package config

import (
	"os"
	"path/filepath"
	"runtime"
)

// Path returns the OS-specific path to the config file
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

// Dir returns the OS-specific config directory
func Dir() string {
	return filepath.Dir(Path())
}

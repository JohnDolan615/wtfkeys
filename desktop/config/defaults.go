package config

// Default returns a Config with sensible default values
func Default() Config {
	return Config{
		Version: 1,
		Enabled: true,
		Languages: Languages{
			Primary:    "ru",
			Secondary:  "en",
			Additional: []string{},
		},
		Behavior: Behavior{
			Mode:           "popup",
			PopupTimeoutMs: 3000,
			Hotkey:         "Ctrl+Shift+S",
		},
		Detection: Detection{
			MinWordLength: 3,
			UseDictionary: true,
		},
		ExcludedApps: []string{
			// Windows IDEs/Editors
			"Code.exe",
			"idea64.exe",
			"devenv.exe",
			// Windows Terminals
			"WindowsTerminal.exe",
			"cmd.exe",
			"powershell.exe",
			"pwsh.exe",
			// macOS IDEs/Editors
			"Code",
			"idea",
			// macOS Terminals
			"Terminal.app",
			"iTerm.app",
		},
		UI: UIConfig{
			StartMinimized:    true,
			ShowNotifications: true,
		},
	}
}

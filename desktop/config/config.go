package config

// Config represents the root configuration structure for WTFKey
type Config struct {
	Version      int          `yaml:"version"`
	Enabled      bool         `yaml:"enabled"`
	Languages    Languages    `yaml:"languages"`
	Behavior     Behavior     `yaml:"behavior"`
	Detection    Detection    `yaml:"detection"`
	ExcludedApps []string     `yaml:"excluded_apps"`
	UI           UIConfig     `yaml:"ui"`
}

// Languages defines the language pairs for keyboard layout switching
type Languages struct {
	Primary    string   `yaml:"primary"`
	Secondary  string   `yaml:"secondary"`
	Additional []string `yaml:"additional_pairs"`
}

// Behavior controls how WTFKey responds to wrong-layout detection
type Behavior struct {
	Mode           string `yaml:"mode"` // popup | hotkey | auto
	PopupTimeoutMs int    `yaml:"popup_timeout_ms"`
	Hotkey         string `yaml:"hotkey"`
}

// Detection configures the wrong-layout detection algorithm
type Detection struct {
	MinWordLength int  `yaml:"min_word_length"`
	UseDictionary bool `yaml:"use_dictionary"`
}

// UIConfig controls the user interface behavior
type UIConfig struct {
	StartMinimized    bool `yaml:"start_minimized"`
	ShowNotifications bool `yaml:"show_notifications"`
}

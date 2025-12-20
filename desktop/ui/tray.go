package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// TrayManager handles system tray icon and menu
type TrayManager struct {
	app        fyne.App
	enabled    bool
	onToggle   func(bool)
	onSettings func()
	onQuit     func()
}

// NewTrayManager creates a new system tray manager
func NewTrayManager(app fyne.App) *TrayManager {
	return &TrayManager{app: app, enabled: true}
}

// Setup configures the tray menu callbacks
func (t *TrayManager) Setup(onToggle func(bool), onSettings, onQuit func()) {
	t.onToggle = onToggle
	t.onSettings = onSettings
	t.onQuit = onQuit

	if desk, ok := t.app.(desktop.App); ok {
		t.updateMenu(desk)
	}
}

func (t *TrayManager) updateMenu(desk desktop.App) {
	// Update tray icon based on enabled state
	desk.SetSystemTrayIcon(GetIcon(t.enabled))

	statusText := "Enabled"
	if !t.enabled {
		statusText = "Disabled"
	}

	menu := fyne.NewMenu("WTFKey",
		fyne.NewMenuItem(statusText, func() {
			t.enabled = !t.enabled
			if t.onToggle != nil {
				t.onToggle(t.enabled)
			}
			t.updateMenu(desk)
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Settings...", t.onSettings),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Quit", t.onQuit),
	)

	desk.SetSystemTrayMenu(menu)
}

// SetEnabled updates the enabled state and refreshes menu
func (t *TrayManager) SetEnabled(enabled bool) {
	t.enabled = enabled
	if desk, ok := t.app.(desktop.App); ok {
		t.updateMenu(desk)
	}
}

// IsEnabled returns current enabled state
func (t *TrayManager) IsEnabled() bool {
	return t.enabled
}

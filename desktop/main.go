package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"fyne.io/fyne/v2/app"

	"github.com/johndolan615/wtfkey/desktop/config"
	"github.com/johndolan615/wtfkey/desktop/keyboard"
	"github.com/johndolan615/wtfkey/desktop/switcher"
	"github.com/johndolan615/wtfkey/desktop/ui"
)

// Build-time variables injected by GoReleaser
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// Global state for config change handling
var (
	cfg                *config.Config
	hotkeyHandler      keyboard.HotkeyHandler
	tray               *ui.TrayManager
	settingsWindow     *ui.SettingsWindow
	popupManager       *ui.PopupManager
	notifier           *ui.Notifier
	buffer             *switcher.Buffer
	detector           *switcher.Detector
	replacer           switcher.Replacer
	foregroundDetector keyboard.ForegroundDetector
	exclusionChecker   *switcher.ExclusionChecker
)

func main() {
	log.Printf("WTFKey %s starting...", version)

	// Load config
	var err error
	cfg, err = config.Load()
	if err != nil {
		log.Printf("Config error: %v, using defaults", err)
		def := config.Default()
		cfg = &def
	}

	// Create Fyne app
	a := app.New()

	// Initialize notifier
	notifier = ui.NewNotifier(a, cfg.UI.ShowNotifications)

	// Initialize keyboard hook
	hook, err := keyboard.NewHook()
	if err != nil {
		log.Fatalf("Cannot create keyboard hook: %v", err)
	}

	// Initialize detector
	detector, err = switcher.NewDetector(cfg)
	if err != nil {
		log.Fatalf("Cannot create detector: %v", err)
	}

	// Initialize replacer
	replacer, err = switcher.NewReplacer()
	if err != nil {
		log.Fatalf("Cannot create replacer: %v", err)
	}

	// Initialize popup manager
	popupManager, err = ui.NewPopupManager(a)
	if err != nil {
		log.Printf("Popup manager error: %v", err)
	}

	// Initialize foreground detector for app exclusions
	foregroundDetector, err = keyboard.NewForegroundDetector()
	if err != nil {
		log.Printf("Foreground detector error: %v", err)
	}

	// Initialize exclusion checker
	exclusionChecker = switcher.NewExclusionChecker(cfg.ExcludedApps)

	// Create buffer with word detection callback
	buffer = switcher.NewBuffer(func(word string) {
		if !cfg.Enabled {
			return
		}

		// Check if current app is excluded
		if foregroundDetector != nil && exclusionChecker != nil {
			activeApp := foregroundDetector.GetActiveApp()
			if activeApp != "" && exclusionChecker.IsExcluded(activeApp) {
				return
			}
		}

		wrong, corrected := detector.Check(word)
		if !wrong {
			return
		}

		switch cfg.Behavior.Mode {
		case "auto":
			// Replace word + the boundary character
			if err := replacer.Replace(len(word)+1, corrected+" "); err != nil {
				log.Printf("Replace error: %v", err)
			}

		case "popup":
			if popupManager != nil {
				// Show popup and handle result in goroutine
				go func(w, c string) {
					resultCh := popupManager.Show(w, c, cfg.Behavior.PopupTimeoutMs)
					result := <-resultCh
					if result == ui.PopupConfirmed {
						if err := replacer.Replace(len(w)+1, c+" "); err != nil {
							log.Printf("Replace error: %v", err)
						}
					}
				}(word, corrected)
			}
		}
		// "hotkey" mode is handled separately by the hotkey handler
	})

	// Setup hotkey for manual conversion (hotkey mode)
	setupHotkeyIfNeeded()

	// Setup system tray
	tray = ui.NewTrayManager(a)
	tray.Setup(
		func(enabled bool) {
			cfg.Enabled = enabled
			notifier.NotifyStatusChange(enabled)
			log.Printf("WTFKey %s", map[bool]string{true: "enabled", false: "disabled"}[enabled])
		},
		func() {
			// Settings callback
			if settingsWindow == nil {
				settingsWindow = ui.NewSettingsWindow(a, cfg, onConfigChange)
			}
			settingsWindow.Show()
		},
		func() {
			log.Println("Quit requested")
			a.Quit()
		},
	)

	// Start keyboard hook
	if err := hook.Start(); err != nil {
		log.Fatalf("Cannot start keyboard hook: %v", err)
	}
	log.Println("Keyboard hook started")

	// Event processing goroutine
	go func() {
		for event := range hook.Events() {
			if event.KeyCode == 0x08 { // VK_BACK
				buffer.Backspace()
			} else if event.Char != 0 {
				buffer.Add(event.Char)
			}
		}
	}()

	// Handle shutdown signals
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutdown signal received")
		a.Quit()
	}()

	// Cleanup on exit
	defer func() {
		hook.Stop()
		log.Println("Keyboard hook stopped")
		if hotkeyHandler != nil {
			hotkeyHandler.Unregister()
			log.Println("Hotkey unregistered")
		}
	}()

	log.Printf("WTFKey %s ready (mode: %s)", version, cfg.Behavior.Mode)

	// Run app (blocks)
	a.Run()
}

// onConfigChange is called when settings are saved
func onConfigChange(newCfg *config.Config) {
	log.Println("Config changed, applying...")

	// Update tray state
	tray.SetEnabled(newCfg.Enabled)

	// Update notifier setting
	if notifier != nil {
		notifier.SetEnabled(newCfg.UI.ShowNotifications)
	}

	// Update exclusion list
	if exclusionChecker != nil {
		exclusionChecker.Update(newCfg.ExcludedApps)
	}

	// Handle hotkey mode changes
	oldMode := cfg.Behavior.Mode
	newMode := newCfg.Behavior.Mode

	if oldMode == "hotkey" && newMode != "hotkey" {
		// Unregister hotkey if switching away from hotkey mode
		if hotkeyHandler != nil {
			hotkeyHandler.Unregister()
			hotkeyHandler = nil
			log.Println("Hotkey unregistered (mode changed)")
		}
	} else if newMode == "hotkey" && (oldMode != "hotkey" || newCfg.Behavior.Hotkey != cfg.Behavior.Hotkey) {
		// Register new hotkey if switching to hotkey mode or hotkey changed
		if hotkeyHandler != nil {
			hotkeyHandler.Unregister()
			hotkeyHandler = nil
		}
		cfg = newCfg // Update config before setting up hotkey
		setupHotkeyIfNeeded()
	}

	// Update config reference
	cfg = newCfg

	log.Printf("Config applied (mode: %s)", cfg.Behavior.Mode)
}

// setupHotkeyIfNeeded registers the hotkey handler if in hotkey mode
func setupHotkeyIfNeeded() {
	if cfg.Behavior.Mode != "hotkey" {
		return
	}

	var err error
	hotkeyHandler, err = keyboard.NewHotkeyHandler(cfg.Behavior.Hotkey, func() {
		word := buffer.Current()
		if len(word) == 0 {
			return
		}
		if wrong, corrected := detector.Check(word); wrong {
			if err := replacer.Replace(len(word), corrected); err != nil {
				log.Printf("Replace error: %v", err)
			}
			buffer.Clear()
		}
	})
	if err != nil {
		log.Printf("Hotkey handler error: %v", err)
		return
	}

	if err := hotkeyHandler.Register(); err != nil {
		log.Printf("Hotkey register error: %v", err)
	} else {
		log.Printf("Hotkey registered: %s", cfg.Behavior.Hotkey)
	}
}

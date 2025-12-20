package ui

import (
	"fmt"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/johndolan615/wtfkey/desktop/config"
)

// SettingsWindow manages the settings UI
type SettingsWindow struct {
	window   fyne.Window
	cfg      *config.Config
	onChange func(*config.Config)

	// Widgets for reading values on save
	enabledCheck      *widget.Check
	startMinimized    *widget.Check
	showNotifications *widget.Check
	primarySelect     *widget.Select
	secondarySelect   *widget.Select
	modeSelect        *widget.Select
	timeoutSlider     *widget.Slider
	timeoutLabel      *widget.Label
	hotkeyEntry       *widget.Entry
	minWordLength     *widget.Entry
	useDictionary     *widget.Check
	exclusions        []string
	exclusionsList    *widget.List
}

// NewSettingsWindow creates a new settings window
func NewSettingsWindow(app fyne.App, cfg *config.Config, onChange func(*config.Config)) *SettingsWindow {
	sw := &SettingsWindow{
		cfg:        cfg,
		onChange:   onChange,
		exclusions: append([]string{}, cfg.ExcludedApps...), // Copy
	}

	sw.window = app.NewWindow("WTFKey Settings")
	sw.window.SetContent(sw.createContent())
	sw.window.Resize(fyne.NewSize(500, 450))
	sw.window.SetFixedSize(false)

	return sw
}

// Show displays the settings window
func (sw *SettingsWindow) Show() {
	// Refresh values from config
	sw.refreshFromConfig()
	sw.window.Show()
	sw.window.CenterOnScreen()
}

// Hide hides the settings window
func (sw *SettingsWindow) Hide() {
	sw.window.Hide()
}

func (sw *SettingsWindow) refreshFromConfig() {
	sw.enabledCheck.SetChecked(sw.cfg.Enabled)
	sw.startMinimized.SetChecked(sw.cfg.UI.StartMinimized)
	sw.showNotifications.SetChecked(sw.cfg.UI.ShowNotifications)
	sw.modeSelect.SetSelected(sw.cfg.Behavior.Mode)
	sw.timeoutSlider.SetValue(float64(sw.cfg.Behavior.PopupTimeoutMs) / 1000)
	sw.hotkeyEntry.SetText(sw.cfg.Behavior.Hotkey)
	sw.minWordLength.SetText(fmt.Sprintf("%d", sw.cfg.Detection.MinWordLength))
	sw.useDictionary.SetChecked(sw.cfg.Detection.UseDictionary)
	sw.exclusions = append([]string{}, sw.cfg.ExcludedApps...)
	if sw.exclusionsList != nil {
		sw.exclusionsList.Refresh()
	}
}

func (sw *SettingsWindow) createContent() fyne.CanvasObject {
	tabs := container.NewAppTabs(
		container.NewTabItem("General", sw.createGeneralTab()),
		container.NewTabItem("Languages", sw.createLanguagesTab()),
		container.NewTabItem("Behavior", sw.createBehaviorTab()),
		container.NewTabItem("Exclusions", sw.createExclusionsTab()),
		container.NewTabItem("About", sw.createAboutTab()),
	)
	tabs.SetTabLocation(container.TabLocationTop)

	saveBtn := widget.NewButton("Save", sw.onSave)
	saveBtn.Importance = widget.HighImportance

	cancelBtn := widget.NewButton("Cancel", func() {
		sw.window.Hide()
	})

	buttons := container.NewHBox(
		layout.NewSpacer(),
		cancelBtn,
		saveBtn,
	)

	return container.NewBorder(nil, buttons, nil, nil, tabs)
}

func (sw *SettingsWindow) createGeneralTab() fyne.CanvasObject {
	sw.enabledCheck = widget.NewCheck("Enable WTFKey", nil)
	sw.enabledCheck.Checked = sw.cfg.Enabled

	sw.startMinimized = widget.NewCheck("Start minimized to tray", nil)
	sw.startMinimized.Checked = sw.cfg.UI.StartMinimized

	sw.showNotifications = widget.NewCheck("Show notifications", nil)
	sw.showNotifications.Checked = sw.cfg.UI.ShowNotifications

	statusCard := widget.NewCard("Status", "", container.NewVBox(
		sw.enabledCheck,
		widget.NewLabel("WTFKey monitors keyboard input and suggests corrections"),
	))

	startupCard := widget.NewCard("Startup", "", container.NewVBox(
		sw.startMinimized,
		sw.showNotifications,
	))

	return container.NewVBox(statusCard, startupCard)
}

func (sw *SettingsWindow) createLanguagesTab() fyne.CanvasObject {
	languages := []string{"Russian (ru)", "English (en)"}

	sw.primarySelect = widget.NewSelect(languages, nil)
	if sw.cfg.Languages.Primary == "ru" {
		sw.primarySelect.SetSelected("Russian (ru)")
	} else {
		sw.primarySelect.SetSelected("English (en)")
	}

	sw.secondarySelect = widget.NewSelect(languages, nil)
	if sw.cfg.Languages.Secondary == "en" {
		sw.secondarySelect.SetSelected("English (en)")
	} else {
		sw.secondarySelect.SetSelected("Russian (ru)")
	}

	pairCard := widget.NewCard("Language Pair", "", container.NewVBox(
		container.NewHBox(widget.NewLabel("Primary:"), sw.primarySelect),
		container.NewHBox(widget.NewLabel("Secondary:"), sw.secondarySelect),
	))

	helpText := widget.NewLabel("Primary language is checked first for dictionary matches.\nWTFKey detects when you type in the wrong keyboard layout.")
	helpText.Wrapping = fyne.TextWrapWord

	return container.NewVBox(pairCard, helpText)
}

func (sw *SettingsWindow) createBehaviorTab() fyne.CanvasObject {
	modes := []string{"popup", "auto", "hotkey"}
	sw.modeSelect = widget.NewSelect(modes, nil)
	sw.modeSelect.SetSelected(sw.cfg.Behavior.Mode)

	modeHelp := widget.NewLabel("")
	modeHelp.Wrapping = fyne.TextWrapWord
	updateModeHelp := func(mode string) {
		switch mode {
		case "popup":
			modeHelp.SetText("Show a confirmation popup before replacing text")
		case "auto":
			modeHelp.SetText("Automatically replace text without confirmation")
		case "hotkey":
			modeHelp.SetText("Replace text only when hotkey is pressed")
		}
	}
	updateModeHelp(sw.cfg.Behavior.Mode)
	sw.modeSelect.OnChanged = updateModeHelp

	modeCard := widget.NewCard("Mode", "", container.NewVBox(
		container.NewHBox(widget.NewLabel("Mode:"), sw.modeSelect),
		modeHelp,
	))

	// Timeout slider (1-10 seconds)
	sw.timeoutSlider = widget.NewSlider(1, 10)
	sw.timeoutSlider.Step = 0.5
	sw.timeoutSlider.Value = float64(sw.cfg.Behavior.PopupTimeoutMs) / 1000
	sw.timeoutLabel = widget.NewLabel(fmt.Sprintf("%.1fs", sw.timeoutSlider.Value))
	sw.timeoutSlider.OnChanged = func(v float64) {
		sw.timeoutLabel.SetText(fmt.Sprintf("%.1fs", v))
	}

	popupCard := widget.NewCard("Popup Settings", "", container.NewVBox(
		container.NewHBox(widget.NewLabel("Timeout:"), sw.timeoutSlider, sw.timeoutLabel),
		widget.NewLabel("How long to show the popup before auto-dismissing"),
	))

	// Hotkey entry
	sw.hotkeyEntry = widget.NewEntry()
	sw.hotkeyEntry.SetText(sw.cfg.Behavior.Hotkey)
	sw.hotkeyEntry.SetPlaceHolder("Ctrl+Shift+S")

	hotkeyCard := widget.NewCard("Hotkey Settings", "", container.NewVBox(
		container.NewHBox(widget.NewLabel("Hotkey:"), sw.hotkeyEntry),
		widget.NewLabel("Key combination to trigger manual replacement"),
	))

	// Detection settings
	sw.minWordLength = widget.NewEntry()
	sw.minWordLength.SetText(fmt.Sprintf("%d", sw.cfg.Detection.MinWordLength))

	sw.useDictionary = widget.NewCheck("Use dictionary validation", nil)
	sw.useDictionary.Checked = sw.cfg.Detection.UseDictionary

	detectionCard := widget.NewCard("Detection", "", container.NewVBox(
		container.NewHBox(widget.NewLabel("Min word length:"), sw.minWordLength),
		sw.useDictionary,
	))

	return container.NewVBox(modeCard, popupCard, hotkeyCard, detectionCard)
}

func (sw *SettingsWindow) createExclusionsTab() fyne.CanvasObject {
	sw.exclusionsList = widget.NewList(
		func() int { return len(sw.exclusions) },
		func() fyne.CanvasObject {
			label := widget.NewLabel("template")
			removeBtn := widget.NewButton("X", nil)
			removeBtn.Importance = widget.LowImportance
			return container.NewBorder(nil, nil, nil, removeBtn, label)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			c := obj.(*fyne.Container)
			label := c.Objects[0].(*widget.Label)
			label.SetText(sw.exclusions[id])

			removeBtn := c.Objects[1].(*widget.Button)
			removeBtn.OnTapped = func() {
				sw.exclusions = append(sw.exclusions[:id], sw.exclusions[id+1:]...)
				sw.exclusionsList.Refresh()
			}
		},
	)
	sw.exclusionsList.Resize(fyne.NewSize(400, 200))

	addEntry := widget.NewEntry()
	addEntry.SetPlaceHolder("Application name (e.g., Code.exe)")

	addBtn := widget.NewButton("Add", func() {
		if addEntry.Text != "" {
			sw.exclusions = append(sw.exclusions, addEntry.Text)
			sw.exclusionsList.Refresh()
			addEntry.SetText("")
		}
	})

	addRow := container.NewBorder(nil, nil, nil, addBtn, addEntry)

	helpText := widget.NewLabel("WTFKey will not run in these applications")
	helpText.TextStyle.Italic = true

	return container.NewBorder(
		helpText,
		addRow,
		nil, nil,
		sw.exclusionsList,
	)
}

func (sw *SettingsWindow) createAboutTab() fyne.CanvasObject {
	versionCard := widget.NewCard("WTFKey", "", container.NewVBox(
		widget.NewLabel("Version: 1.0.0-mvp"),
		widget.NewLabel("Keyboard layout switcher for Russian/English"),
		widget.NewLabel(""),
		widget.NewLabel("Automatically detects when you type in the wrong"),
		widget.NewLabel("keyboard layout and offers to correct it."),
	))

	linksCard := widget.NewCard("Links", "", container.NewVBox(
		widget.NewHyperlink("GitHub Repository", parseURL("https://github.com/JohnDolan615/wtfkeys")),
		widget.NewHyperlink("Report Issue", parseURL("https://github.com/JohnDolan615/wtfkeys/issues")),
	))

	licenseCard := widget.NewCard("License", "", container.NewVBox(
		widget.NewLabel("PolyForm Noncommercial 1.0.0"),
	))

	return container.NewVBox(versionCard, linksCard, licenseCard)
}

func (sw *SettingsWindow) onSave() {
	// Update config from UI state
	sw.cfg.Enabled = sw.enabledCheck.Checked
	sw.cfg.UI.StartMinimized = sw.startMinimized.Checked
	sw.cfg.UI.ShowNotifications = sw.showNotifications.Checked

	// Parse language selections
	if sw.primarySelect.Selected == "Russian (ru)" {
		sw.cfg.Languages.Primary = "ru"
	} else {
		sw.cfg.Languages.Primary = "en"
	}
	if sw.secondarySelect.Selected == "English (en)" {
		sw.cfg.Languages.Secondary = "en"
	} else {
		sw.cfg.Languages.Secondary = "ru"
	}

	sw.cfg.Behavior.Mode = sw.modeSelect.Selected
	sw.cfg.Behavior.PopupTimeoutMs = int(sw.timeoutSlider.Value * 1000)
	sw.cfg.Behavior.Hotkey = sw.hotkeyEntry.Text

	// Parse min word length
	var minLen int
	if _, err := fmt.Sscanf(sw.minWordLength.Text, "%d", &minLen); err == nil && minLen > 0 {
		sw.cfg.Detection.MinWordLength = minLen
	}
	sw.cfg.Detection.UseDictionary = sw.useDictionary.Checked

	sw.cfg.ExcludedApps = append([]string{}, sw.exclusions...)

	// Save to file
	if err := sw.cfg.Save(); err != nil {
		dialog.ShowError(err, sw.window)
		return
	}

	// Notify main app of changes
	if sw.onChange != nil {
		sw.onChange(sw.cfg)
	}

	sw.window.Hide()
}

func parseURL(urlStr string) *url.URL {
	u, _ := url.Parse(urlStr)
	return u
}

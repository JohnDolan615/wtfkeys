package ui

import (
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// PopupResult represents the user's response to the popup
type PopupResult int

const (
	// PopupConfirmed means the user accepted the correction
	PopupConfirmed PopupResult = iota
	// PopupDismissed means the user cancelled the popup
	PopupDismissed
	// PopupTimedOut means the popup auto-dismissed after timeout
	PopupTimedOut
)

// PopupManager handles showing and hiding the correction popup
type PopupManager struct {
	app           fyne.App
	cursorLocator CursorLocator
	window        fyne.Window

	mu           sync.Mutex
	visible      bool
	resultChan   chan PopupResult
	timeoutTimer *time.Timer

	// UI elements
	originalLabel  *widget.Label
	correctedLabel *widget.Label
}

// NewPopupManager creates a new popup manager
func NewPopupManager(app fyne.App) (*PopupManager, error) {
	cursorLocator, err := NewCursorLocator()
	if err != nil {
		// Non-fatal: cursor positioning will just center on screen
		cursorLocator = nil
	}

	pm := &PopupManager{
		app:           app,
		cursorLocator: cursorLocator,
	}

	pm.createWindow()
	return pm, nil
}

func (pm *PopupManager) createWindow() {
	pm.window = pm.app.NewWindow("")
	pm.window.SetPadded(true)

	// Create labels
	pm.originalLabel = widget.NewLabel("")
	pm.originalLabel.TextStyle = fyne.TextStyle{Monospace: true}

	arrowLabel := widget.NewLabel("  ->  ")

	pm.correctedLabel = widget.NewLabel("")
	pm.correctedLabel.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}

	suggestionRow := container.NewHBox(
		pm.originalLabel,
		arrowLabel,
		pm.correctedLabel,
	)

	// Instructions
	hint := widget.NewLabel("Enter to confirm, Esc to cancel")
	hint.TextStyle = fyne.TextStyle{Italic: true}
	hint.Alignment = fyne.TextAlignCenter

	// Confirm button
	confirmBtn := widget.NewButton("Replace", func() {
		pm.handleResult(PopupConfirmed)
	})
	confirmBtn.Importance = widget.HighImportance

	dismissBtn := widget.NewButton("Cancel", func() {
		pm.handleResult(PopupDismissed)
	})

	buttons := container.NewHBox(dismissBtn, confirmBtn)

	content := container.NewVBox(
		suggestionRow,
		hint,
		buttons,
	)

	// Wrap in a card for visibility
	card := widget.NewCard("WTFKey Suggestion", "", content)

	pm.window.SetContent(card)
	pm.window.SetFixedSize(true)

	// Handle keyboard events
	pm.window.Canvas().SetOnTypedKey(pm.onKey)

	// Handle window close
	pm.window.SetCloseIntercept(func() {
		pm.handleResult(PopupDismissed)
	})
}

// Show displays the popup with the correction suggestion
// Returns a channel that will receive the result
func (pm *PopupManager) Show(original, corrected string, timeoutMs int) <-chan PopupResult {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	// Cancel any existing popup
	if pm.visible {
		pm.hideInternal(PopupDismissed)
	}

	pm.resultChan = make(chan PopupResult, 1)

	// Update labels
	pm.originalLabel.SetText(original)
	pm.correctedLabel.SetText(corrected)

	// Resize window to fit content
	pm.window.Resize(fyne.NewSize(300, 120))

	// Position near cursor if possible
	if pm.cursorLocator != nil {
		pos, err := pm.cursorLocator.GetCaretPosition()
		if err == nil {
			// Position slightly below and to the right of cursor
			pm.positionWindow(pos.X+10, pos.Y+20)
		} else {
			pm.window.CenterOnScreen()
		}
	} else {
		pm.window.CenterOnScreen()
	}

	// Start timeout
	if timeoutMs > 0 {
		pm.timeoutTimer = time.AfterFunc(time.Duration(timeoutMs)*time.Millisecond, func() {
			pm.handleResult(PopupTimedOut)
		})
	}

	pm.visible = true
	pm.window.Show()

	return pm.resultChan
}

// Hide dismisses the popup
func (pm *PopupManager) Hide() {
	pm.handleResult(PopupDismissed)
}

func (pm *PopupManager) handleResult(result PopupResult) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.hideInternal(result)
}

func (pm *PopupManager) hideInternal(result PopupResult) {
	if !pm.visible {
		return
	}

	if pm.timeoutTimer != nil {
		pm.timeoutTimer.Stop()
		pm.timeoutTimer = nil
	}

	pm.visible = false
	pm.window.Hide()

	if pm.resultChan != nil {
		pm.resultChan <- result
		close(pm.resultChan)
		pm.resultChan = nil
	}
}

func (pm *PopupManager) onKey(event *fyne.KeyEvent) {
	switch event.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		pm.handleResult(PopupConfirmed)
	case fyne.KeyEscape:
		pm.handleResult(PopupDismissed)
	}
}

// positionWindow positions the window at absolute screen coordinates
// Note: Fyne v2 doesn't have direct window positioning API
// This is a best-effort implementation
func (pm *PopupManager) positionWindow(x, y int) {
	// Fyne doesn't support absolute positioning directly
	// For now, center on screen as fallback
	// Platform-specific implementation could be added later
	pm.window.CenterOnScreen()
}

// IsVisible returns whether the popup is currently visible
func (pm *PopupManager) IsVisible() bool {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	return pm.visible
}

package ui

import "fyne.io/fyne/v2"

// Notifier handles system notifications for WTFKey
type Notifier struct {
	app     fyne.App
	enabled bool
}

// NewNotifier creates a new notification manager
func NewNotifier(app fyne.App, enabled bool) *Notifier {
	return &Notifier{app: app, enabled: enabled}
}

// SetEnabled updates whether notifications are shown
func (n *Notifier) SetEnabled(enabled bool) {
	n.enabled = enabled
}

// IsEnabled returns whether notifications are enabled
func (n *Notifier) IsEnabled() bool {
	return n.enabled
}

// Notify sends a system notification if notifications are enabled
func (n *Notifier) Notify(title, message string) {
	if !n.enabled {
		return
	}
	n.app.SendNotification(&fyne.Notification{
		Title:   title,
		Content: message,
	})
}

// NotifyStatusChange sends a notification when enabled/disabled state changes
func (n *Notifier) NotifyStatusChange(enabled bool) {
	status := "enabled"
	if !enabled {
		status = "disabled"
	}
	n.Notify("WTFKey", "Layout switching "+status)
}

// NotifyReplacement sends a notification when text is replaced
func (n *Notifier) NotifyReplacement(original, corrected string) {
	n.Notify("WTFKey", original+" → "+corrected)
}

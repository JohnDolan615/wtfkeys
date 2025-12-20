//go:build darwin

package keyboard

import "errors"

type darwinHotkeyHandler struct {
	triggered chan struct{}
}

func newPlatformHotkeyHandler(hotkey string, callback func()) (HotkeyHandler, error) {
	return &darwinHotkeyHandler{
		triggered: make(chan struct{}, 1),
	}, nil
}

func (h *darwinHotkeyHandler) Register() error {
	return errors.New("hotkey registration not implemented on macOS")
}

func (h *darwinHotkeyHandler) Unregister() {
	// No-op on macOS
}

func (h *darwinHotkeyHandler) Wait() <-chan struct{} {
	return h.triggered
}

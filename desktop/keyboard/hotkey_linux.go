//go:build linux

package keyboard

import "errors"

type linuxHotkeyHandler struct {
	triggered chan struct{}
}

func newPlatformHotkeyHandler(hotkey string, callback func()) (HotkeyHandler, error) {
	return &linuxHotkeyHandler{
		triggered: make(chan struct{}, 1),
	}, nil
}

func (h *linuxHotkeyHandler) Register() error {
	return errors.New("hotkey registration not implemented on Linux")
}

func (h *linuxHotkeyHandler) Unregister() {
	// No-op on Linux
}

func (h *linuxHotkeyHandler) Wait() <-chan struct{} {
	return h.triggered
}

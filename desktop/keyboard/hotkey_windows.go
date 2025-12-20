//go:build windows

package keyboard

import (
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procRegisterHotKey   = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey = user32.NewProc("UnregisterHotKey")
	procPeekMessage      = user32.NewProc("PeekMessageW")
)

const (
	WM_HOTKEY = 0x0312
	PM_REMOVE = 0x0001
)

type windowsHotkeyHandler struct {
	hotkey    string
	modifiers uint
	vk        uint
	callback  func()
	hotkeyID  int
	stop      chan struct{}
	triggered chan struct{}
	mu        sync.Mutex
	running   bool
}

func newPlatformHotkeyHandler(hotkey string, callback func()) (HotkeyHandler, error) {
	mods, vk := ParseHotkey(hotkey)
	return &windowsHotkeyHandler{
		hotkey:    hotkey,
		modifiers: mods,
		vk:        vk,
		callback:  callback,
		hotkeyID:  1,
		stop:      make(chan struct{}),
		triggered: make(chan struct{}, 1),
	}, nil
}

// Register registers the global hotkey with Windows
func (h *windowsHotkeyHandler) Register() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.running {
		return nil // Already registered
	}

	// RegisterHotKey(NULL, id, modifiers, vk)
	ret, _, err := procRegisterHotKey.Call(
		0,
		uintptr(h.hotkeyID),
		uintptr(h.modifiers),
		uintptr(h.vk),
	)
	if ret == 0 {
		return err
	}

	h.running = true
	go h.pollLoop()
	return nil
}

// Unregister removes the global hotkey registration
func (h *windowsHotkeyHandler) Unregister() {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.running {
		return
	}

	close(h.stop)
	h.running = false
	procUnregisterHotKey.Call(0, uintptr(h.hotkeyID))
}

// Wait returns a channel that signals when the hotkey is pressed
func (h *windowsHotkeyHandler) Wait() <-chan struct{} {
	return h.triggered
}

// pollLoop polls for hotkey messages
func (h *windowsHotkeyHandler) pollLoop() {
	var msg MSG
	for {
		select {
		case <-h.stop:
			return
		default:
			ret, _, _ := procPeekMessage.Call(
				uintptr(unsafe.Pointer(&msg)),
				0,
				WM_HOTKEY,
				WM_HOTKEY,
				PM_REMOVE,
			)
			if ret != 0 && msg.Message == WM_HOTKEY {
				if h.callback != nil {
					h.callback()
				}
				select {
				case h.triggered <- struct{}{}:
				default:
					// Channel full, skip
				}
			}
			// Small sleep to avoid busy-waiting
			windows.SleepEx(10, false)
		}
	}
}

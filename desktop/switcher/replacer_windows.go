//go:build windows

package switcher

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32        = windows.NewLazySystemDLL("user32.dll")
	procSendInput = user32.NewProc("SendInput")
)

const (
	INPUT_KEYBOARD    = 1
	KEYEVENTF_KEYUP   = 0x0002
	KEYEVENTF_UNICODE = 0x0004
	VK_BACK           = 0x08
)

// KEYBDINPUT contains information about a simulated keyboard event
type KEYBDINPUT struct {
	Vk        uint16
	Scan      uint16
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

// INPUT contains information about an input event (keyboard, mouse, or hardware)
type INPUT struct {
	Type uint32
	Ki   KEYBDINPUT
	_    [8]byte // padding for union alignment
}

type windowsReplacer struct{}

func newPlatformReplacer() (Replacer, error) {
	return &windowsReplacer{}, nil
}

// Replace deletes oldLen characters using backspace and types newText
func (r *windowsReplacer) Replace(oldLen int, newText string) error {
	// 1. Send oldLen backspaces to delete the old text
	for i := 0; i < oldLen; i++ {
		sendKey(VK_BACK, 0, 0)
		sendKey(VK_BACK, 0, KEYEVENTF_KEYUP)
	}

	// 2. Send newText as Unicode characters
	for _, char := range newText {
		sendKey(0, uint16(char), KEYEVENTF_UNICODE)
		sendKey(0, uint16(char), KEYEVENTF_UNICODE|KEYEVENTF_KEYUP)
	}

	return nil
}

// sendKey sends a single keyboard input event
func sendKey(vk uint16, scan uint16, flags uint32) {
	input := INPUT{
		Type: INPUT_KEYBOARD,
		Ki: KEYBDINPUT{
			Vk:    vk,
			Scan:  scan,
			Flags: flags,
		},
	}
	procSendInput.Call(1, uintptr(unsafe.Pointer(&input)), unsafe.Sizeof(input))
}

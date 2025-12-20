//go:build windows

package keyboard

import (
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procSetWindowsHookEx    = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx      = user32.NewProc("CallNextHookEx")
	procGetMessage          = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessage     = user32.NewProc("DispatchMessageW")
	procGetKeyState         = user32.NewProc("GetKeyState")
	procToUnicode           = user32.NewProc("ToUnicode")
	procGetKeyboardState    = user32.NewProc("GetKeyboardState")
)

const (
	WH_KEYBOARD_LL = 13

	WM_KEYDOWN    = 0x0100
	WM_KEYUP      = 0x0101
	WM_SYSKEYDOWN = 0x0104
	WM_SYSKEYUP   = 0x0105

	VK_SHIFT   = 0x10
	VK_CONTROL = 0x11
	VK_MENU    = 0x12 // Alt key
	VK_LWIN    = 0x5B
	VK_RWIN    = 0x5C
)

// KBDLLHOOKSTRUCT contains information about a low-level keyboard input event
type KBDLLHOOKSTRUCT struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

// MSG structure for Windows message
type MSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

type windowsHook struct {
	hookHandle uintptr
	events     chan KeyEvent
	stop       chan struct{}
	stopped    bool
	mu         sync.Mutex
}

// newPlatformHook creates a Windows-specific keyboard hook
func newPlatformHook() (Hook, error) {
	return &windowsHook{
		events: make(chan KeyEvent, 100),
		stop:   make(chan struct{}),
	}, nil
}

// Start begins capturing keyboard events
func (h *windowsHook) Start() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.hookHandle != 0 {
		return nil // Already started
	}

	// Create the callback
	callback := syscall.NewCallback(h.keyboardProc)

	// Install the hook
	handle, _, err := procSetWindowsHookEx.Call(
		WH_KEYBOARD_LL,
		callback,
		0,
		0,
	)
	if handle == 0 {
		return err
	}
	h.hookHandle = handle

	// Start message loop in goroutine
	go h.messageLoop()

	return nil
}

// Stop stops capturing keyboard events
func (h *windowsHook) Stop() {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.stopped {
		return
	}
	h.stopped = true

	close(h.stop)

	if h.hookHandle != 0 {
		procUnhookWindowsHookEx.Call(h.hookHandle)
		h.hookHandle = 0
	}

	close(h.events)
}

// Events returns channel of key events
func (h *windowsHook) Events() <-chan KeyEvent {
	return h.events
}

// keyboardProc is the callback function for keyboard events
func (h *windowsHook) keyboardProc(nCode int, wParam uintptr, lParam uintptr) uintptr {
	if nCode >= 0 {
		// Only process key down events
		if wParam == WM_KEYDOWN || wParam == WM_SYSKEYDOWN {
			kbStruct := (*KBDLLHOOKSTRUCT)(unsafe.Pointer(lParam))

			// Get modifier states
			mods := Modifiers{
				Shift: isKeyPressed(VK_SHIFT),
				Ctrl:  isKeyPressed(VK_CONTROL),
				Alt:   isKeyPressed(VK_MENU),
				Meta:  isKeyPressed(VK_LWIN) || isKeyPressed(VK_RWIN),
			}

			// Convert virtual key to character
			char := vkToChar(kbStruct.VkCode, kbStruct.ScanCode, mods.Shift)

			event := KeyEvent{
				Char:      char,
				KeyCode:   uint16(kbStruct.VkCode),
				Modifiers: mods,
				Timestamp: time.Now(),
			}

			// Non-blocking send to avoid blocking the hook
			select {
			case h.events <- event:
			default:
				// Channel full, drop event
			}
		}
	}

	// Always call the next hook
	ret, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
	return ret
}

// messageLoop runs the Windows message pump required for the hook to work
func (h *windowsHook) messageLoop() {
	var msg MSG
	for {
		select {
		case <-h.stop:
			return
		default:
			// GetMessage blocks until a message is available
			ret, _, _ := procGetMessage.Call(
				uintptr(unsafe.Pointer(&msg)),
				0,
				0,
				0,
			)
			if ret == 0 || ret == ^uintptr(0) {
				// WM_QUIT or error
				return
			}

			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}
}

// isKeyPressed checks if a virtual key is currently pressed
func isKeyPressed(vk int) bool {
	ret, _, _ := procGetKeyState.Call(uintptr(vk))
	// High-order bit is set if key is down
	return (ret & 0x8000) != 0
}

// vkToChar converts a virtual key code to a character
func vkToChar(vkCode, scanCode uint32, shift bool) rune {
	// Get keyboard state
	var keyState [256]byte
	procGetKeyboardState.Call(uintptr(unsafe.Pointer(&keyState[0])))

	// Convert to unicode
	var unicodeChar [2]uint16
	ret, _, _ := procToUnicode.Call(
		uintptr(vkCode),
		uintptr(scanCode),
		uintptr(unsafe.Pointer(&keyState[0])),
		uintptr(unsafe.Pointer(&unicodeChar[0])),
		2,
		0,
	)

	if ret == 1 {
		return rune(unicodeChar[0])
	}

	return 0
}

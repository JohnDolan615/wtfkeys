//go:build windows

package ui

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                       = windows.NewLazySystemDLL("user32.dll")
	procGetGUIThreadInfo         = user32.NewProc("GetGUIThreadInfo")
	procClientToScreen           = user32.NewProc("ClientToScreen")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procGetCursorPos             = user32.NewProc("GetCursorPos")
)

// GUITHREADINFO structure for GetGUIThreadInfo
type guiThreadInfo struct {
	CbSize        uint32
	Flags         uint32
	HwndActive    uintptr
	HwndFocus     uintptr
	HwndCapture   uintptr
	HwndMenuOwner uintptr
	HwndMoveSize  uintptr
	HwndCaret     uintptr
	RcCaret       rect
}

type rect struct {
	Left, Top, Right, Bottom int32
}

type point struct {
	X, Y int32
}

type windowsCursorLocator struct{}

func newPlatformCursorLocator() (CursorLocator, error) {
	return &windowsCursorLocator{}, nil
}

func (c *windowsCursorLocator) GetCaretPosition() (*CursorPosition, error) {
	// Get foreground window and its thread
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return c.fallbackToMouseCursor()
	}

	var processID uint32
	threadID, _, _ := procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&processID)))

	// Get GUI thread info to find caret position
	gti := guiThreadInfo{CbSize: uint32(unsafe.Sizeof(guiThreadInfo{}))}
	ret, _, _ := procGetGUIThreadInfo.Call(threadID, uintptr(unsafe.Pointer(&gti)))

	if ret == 0 || gti.HwndCaret == 0 {
		// No caret in focused window, fall back to mouse cursor
		return c.fallbackToMouseCursor()
	}

	// Convert client coordinates to screen coordinates
	pt := point{X: gti.RcCaret.Left, Y: gti.RcCaret.Bottom}
	procClientToScreen.Call(gti.HwndCaret, uintptr(unsafe.Pointer(&pt)))

	return &CursorPosition{X: int(pt.X), Y: int(pt.Y)}, nil
}

func (c *windowsCursorLocator) fallbackToMouseCursor() (*CursorPosition, error) {
	var pt point
	ret, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if ret == 0 {
		return nil, errors.New("failed to get cursor position")
	}
	return &CursorPosition{X: int(pt.X), Y: int(pt.Y)}, nil
}

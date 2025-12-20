//go:build windows

package keyboard

import (
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows API procs for foreground detection
// Note: user32 is already defined in hook_windows.go
var (
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
)

type windowsForegroundDetector struct{}

func newPlatformForegroundDetector() (ForegroundDetector, error) {
	return &windowsForegroundDetector{}, nil
}

// GetActiveApp returns the executable name of the currently focused application
func (d *windowsForegroundDetector) GetActiveApp() string {
	// Get the foreground window handle
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return ""
	}

	// Get the process ID of the window
	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return ""
	}

	// Open the process to query its executable name
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(handle)

	// Get the full path of the executable
	var buf [windows.MAX_PATH]uint16
	size := uint32(len(buf))
	err = windows.QueryFullProcessImageName(handle, 0, &buf[0], &size)
	if err != nil {
		return ""
	}

	// Convert to string and extract just the filename
	fullPath := syscall.UTF16ToString(buf[:size])
	return filepath.Base(fullPath)
}

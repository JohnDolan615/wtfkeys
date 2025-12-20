package ui

// CursorPosition represents screen coordinates of the text cursor
type CursorPosition struct {
	X int
	Y int
}

// CursorLocator retrieves the current text cursor (caret) position
type CursorLocator interface {
	// GetCaretPosition returns the text cursor position in screen coordinates
	// Returns (nil, error) if position cannot be determined
	GetCaretPosition() (*CursorPosition, error)
}

// NewCursorLocator creates a platform-specific cursor locator
func NewCursorLocator() (CursorLocator, error) {
	return newPlatformCursorLocator()
}

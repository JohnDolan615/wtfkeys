package keyboard

// ForegroundDetector provides platform-specific detection of the currently active application
type ForegroundDetector interface {
	// GetActiveApp returns the executable name of the currently focused application
	// Returns empty string if detection fails or is not implemented
	GetActiveApp() string
}

// NewForegroundDetector creates a platform-specific foreground detector
func NewForegroundDetector() (ForegroundDetector, error) {
	return newPlatformForegroundDetector()
}

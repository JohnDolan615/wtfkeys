//go:build darwin

package keyboard

type darwinForegroundDetector struct{}

func newPlatformForegroundDetector() (ForegroundDetector, error) {
	return &darwinForegroundDetector{}, nil
}

// GetActiveApp returns empty string on macOS (not yet implemented)
// Exclusion checking will be skipped when this returns empty
func (d *darwinForegroundDetector) GetActiveApp() string {
	return ""
}

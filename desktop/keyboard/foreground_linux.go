//go:build linux

package keyboard

type linuxForegroundDetector struct{}

func newPlatformForegroundDetector() (ForegroundDetector, error) {
	return &linuxForegroundDetector{}, nil
}

// GetActiveApp returns empty string on Linux (not yet implemented)
// Exclusion checking will be skipped when this returns empty
func (d *linuxForegroundDetector) GetActiveApp() string {
	return ""
}

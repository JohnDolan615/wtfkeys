package switcher

// Replacer handles text replacement by simulating backspace and typing corrected text
type Replacer interface {
	// Replace deletes oldLen characters and types newText
	Replace(oldLen int, newText string) error
}

// NewReplacer creates a platform-specific text replacer
func NewReplacer() (Replacer, error) {
	return newPlatformReplacer()
}

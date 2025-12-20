//go:build darwin

package switcher

import "errors"

type darwinReplacer struct{}

func newPlatformReplacer() (Replacer, error) {
	return &darwinReplacer{}, nil
}

func (r *darwinReplacer) Replace(oldLen int, newText string) error {
	return errors.New("text replacement not implemented on macOS")
}

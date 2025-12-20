//go:build linux

package switcher

import "errors"

type linuxReplacer struct{}

func newPlatformReplacer() (Replacer, error) {
	return &linuxReplacer{}, nil
}

func (r *linuxReplacer) Replace(oldLen int, newText string) error {
	return errors.New("text replacement not implemented on Linux")
}

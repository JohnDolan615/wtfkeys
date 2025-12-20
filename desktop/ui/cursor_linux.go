//go:build linux

package ui

import "errors"

type linuxCursorLocator struct{}

func newPlatformCursorLocator() (CursorLocator, error) {
	return &linuxCursorLocator{}, nil
}

func (c *linuxCursorLocator) GetCaretPosition() (*CursorPosition, error) {
	return nil, errors.New("cursor position not implemented on Linux")
}

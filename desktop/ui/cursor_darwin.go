//go:build darwin

package ui

import "errors"

type darwinCursorLocator struct{}

func newPlatformCursorLocator() (CursorLocator, error) {
	return &darwinCursorLocator{}, nil
}

func (c *darwinCursorLocator) GetCaretPosition() (*CursorPosition, error) {
	return nil, errors.New("cursor position not implemented on macOS")
}

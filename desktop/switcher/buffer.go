package switcher

import (
	"sync"
	"unicode"
)

// Buffer collects typed characters and detects word boundaries
type Buffer struct {
	mu     sync.Mutex
	chars  []rune
	onWord func(word string)
}

// NewBuffer creates a new input buffer with a callback for completed words
func NewBuffer(onWord func(string)) *Buffer {
	return &Buffer{
		chars:  make([]rune, 0, 64),
		onWord: onWord,
	}
}

// Add adds a character to the buffer. If the character is a word boundary,
// the current word is emitted via the onWord callback and the buffer is cleared.
func (b *Buffer) Add(r rune) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.isWordBoundary(r) {
		if len(b.chars) > 0 {
			word := string(b.chars)
			b.chars = b.chars[:0]
			if b.onWord != nil {
				go b.onWord(word)
			}
		}
		return
	}

	b.chars = append(b.chars, r)
}

// Backspace removes the last character from the buffer
func (b *Buffer) Backspace() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if len(b.chars) > 0 {
		b.chars = b.chars[:len(b.chars)-1]
	}
}

// Clear clears the buffer without emitting a word
func (b *Buffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.chars = b.chars[:0]
}

// Current returns the current buffer contents as a string
func (b *Buffer) Current() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(b.chars)
}

// Len returns the number of characters in the buffer
func (b *Buffer) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.chars)
}

// isWordBoundary returns true if the character marks a word boundary
func (b *Buffer) isWordBoundary(r rune) bool {
	return unicode.IsSpace(r) ||
		r == '.' || r == ',' || r == '!' ||
		r == '?' || r == ';' || r == ':' ||
		r == '(' || r == ')' || r == '[' || r == ']' ||
		r == '{' || r == '}' || r == '<' || r == '>'
}

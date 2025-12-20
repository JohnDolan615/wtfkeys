# Task: Input Buffer

**ID:** GO-013
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** Medium
**Status:** COMPLETED

## Description

Implement a buffer to collect typed characters and detect word boundaries.

## Acceptance Criteria

- [x] Collect characters as user types
- [x] Detect word boundary (space, enter, punctuation)
- [x] Emit completed words for checking
- [x] Clear buffer on word boundary
- [x] Handle backspace (remove last char from buffer)

## Implementation

```go
// switcher/buffer.go
package switcher

import (
    "strings"
    "sync"
    "unicode"
)

type Buffer struct {
    mu      sync.Mutex
    chars   []rune
    onWord  func(word string)
}

func NewBuffer(onWord func(string)) *Buffer {
    return &Buffer{
        chars:  make([]rune, 0, 64),
        onWord: onWord,
    }
}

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

func (b *Buffer) Backspace() {
    b.mu.Lock()
    defer b.mu.Unlock()

    if len(b.chars) > 0 {
        b.chars = b.chars[:len(b.chars)-1]
    }
}

func (b *Buffer) Clear() {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.chars = b.chars[:0]
}

func (b *Buffer) Current() string {
    b.mu.Lock()
    defer b.mu.Unlock()
    return string(b.chars)
}

func (b *Buffer) isWordBoundary(r rune) bool {
    return unicode.IsSpace(r) ||
           r == '.' || r == ',' || r == '!' ||
           r == '?' || r == ';' || r == ':'
}
```

## Usage

```go
detector := NewDetector(cfg)

buffer := NewBuffer(func(word string) {
    if wrong, corrected := detector.Check(word); wrong {
        replacer.Replace(len(word), corrected)
    }
})

// In event loop:
for event := range hook.Events() {
    if event.KeyCode == VK_BACKSPACE {
        buffer.Backspace()
    } else {
        buffer.Add(event.Char)
    }
}
```

## Files to Create

- `desktop/switcher/buffer.go`
- `desktop/switcher/buffer_test.go`

## Dependencies

- GO-009 (Wrong Layout Detector) - COMPLETED

## Completion Summary

Successfully implemented input buffer with:
- `Buffer` struct with thread-safe character collection
- `NewBuffer(onWord func(string)) *Buffer` - Creates buffer with word completion callback
- `Add(r rune)` - Adds character, triggers callback on word boundary
- `Backspace()` - Removes last character
- `Clear()` - Clears buffer without triggering callback
- `Current() string` - Returns current buffer contents
- `Len() int` - Returns buffer length
- Word boundary detection for: space, tab, newline, `.`, `,`, `!`, `?`, `;`, `:`, `(`, `)`, `[`, `]`, `{`, `}`, `<`, `>`
- Callback runs in goroutine to avoid blocking key events
- Thread-safe with sync.Mutex

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/switcher/buffer.go`
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/switcher/buffer_test.go`

## Verification

All tests pass:
```bash
cd desktop && go test ./switcher/...
# ok      github.com/johndolan615/wtfkey/desktop/switcher    0.460s
```

## Next Steps

- GO-014: Hotkey Handler implementation

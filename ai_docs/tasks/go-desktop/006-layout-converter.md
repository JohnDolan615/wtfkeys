# Task: Layout Converter

**ID:** GO-006
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** Low
**Status:** COMPLETED

## Description

Implement text conversion between keyboard layouts.

## Acceptance Criteria

- [x] `Convert(text, from, to)` converts text between layouts
- [x] Converts "ghbdtn" → "привет" (EN→RU)
- [x] Converts "привет" → "ghbdtn" (RU→EN)
- [x] Preserves characters not in mapping

## Implementation

```go
// switcher/converter.go
package switcher

import "strings"

type Converter struct{}

func NewConverter() *Converter {
    return &Converter{}
}

func (c *Converter) Convert(text string, from, to string) string {
    m := c.getMap(from, to)
    if m == nil {
        return text
    }

    var result strings.Builder
    for _, r := range text {
        if mapped, ok := m[r]; ok {
            result.WriteRune(mapped)
        } else {
            result.WriteRune(r)
        }
    }
    return result.String()
}

func (c *Converter) EnToRu(text string) string {
    return c.Convert(text, "en", "ru")
}

func (c *Converter) RuToEn(text string) string {
    return c.Convert(text, "ru", "en")
}

func (c *Converter) getMap(from, to string) map[rune]rune {
    if from == "en" && to == "ru" {
        return enToRu
    }
    if from == "ru" && to == "en" {
        return ruToEn
    }
    return nil
}
```

## Test Cases

```go
func TestConverter(t *testing.T) {
    c := NewConverter()

    tests := []struct {
        input string
        from  string
        to    string
        want  string
    }{
        {"ghbdtn", "en", "ru", "привет"},
        {"привет", "ru", "en", "ghbdtn"},
        {"hello", "en", "ru", "руддщ"},
        {"123", "en", "ru", "123"}, // numbers preserved
    }

    for _, tt := range tests {
        got := c.Convert(tt.input, tt.from, tt.to)
        if got != tt.want {
            t.Errorf("Convert(%q, %s, %s) = %q; want %q",
                tt.input, tt.from, tt.to, got, tt.want)
        }
    }
}
```

## Files to Create

- `desktop/switcher/converter.go`
- `desktop/switcher/converter_test.go`

## Dependencies

- GO-005 (Keyboard Mapping) - COMPLETED

## Completion Summary

Successfully implemented layout converter with `Converter` type providing:
- `Convert(text, from, to string) string` - Generic bidirectional conversion
- `EnToRu(text string) string` - Convenience wrapper for EN→RU
- `RuToEn(text string) string` - Convenience wrapper for RU→EN
- Uses `strings.Builder` for efficient string construction
- Preserves unmapped characters (numbers, punctuation, etc.)

All 4 test cases pass successfully.

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/switcher/converter.go`
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/switcher/converter_test.go`

## Verification

Build and test verification completed successfully:
```bash
cd desktop && go build
cd desktop && go test ./switcher/...
# ok      github.com/johndolan615/wtfkey/desktop/switcher    0.201s
```

## Next Steps

- GO-007: Implement wrong layout detection

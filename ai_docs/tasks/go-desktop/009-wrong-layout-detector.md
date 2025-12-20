# Task: Wrong Layout Detector

**ID:** GO-009
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** Medium
**Status:** COMPLETED

## Description

Implement algorithm to detect text typed in wrong keyboard layout.

## Acceptance Criteria

- [x] Detect "ghbdtn" as Russian text in EN layout → returns "привет"
- [x] Return false for valid words in current layout
- [x] Respect `min_word_length` setting (default: 3)
- [x] Accuracy >95% on words >3 characters

## Algorithm

```
Input: "ghbdtn"
1. Check length >= min_word_length (3)
2. Check if input is valid word in current layout → NO
3. Convert to other layout: "ghbdtn" → "привет"
4. Check if converted is valid word → YES
5. Return (true, "привет")
```

## Implementation

```go
// switcher/detector.go
package switcher

import (
    "github.com/johndolan615/wtfkey/desktop/config"
    "github.com/johndolan615/wtfkey/desktop/dictionary"
)

type Detector struct {
    cfg       *config.Config
    converter *Converter
    dictRu    *dictionary.Dictionary
    dictEn    *dictionary.Dictionary
}

func NewDetector(cfg *config.Config) (*Detector, error) {
    dictRu, err := dictionary.Load("ru")
    if err != nil {
        return nil, err
    }

    dictEn, err := dictionary.Load("en")
    if err != nil {
        return nil, err
    }

    return &Detector{
        cfg:       cfg,
        converter: NewConverter(),
        dictRu:    dictRu,
        dictEn:    dictEn,
    }, nil
}

func (d *Detector) Check(text string) (wrong bool, corrected string) {
    if len(text) < d.cfg.Detection.MinWordLength {
        return false, ""
    }

    // Try EN→RU: "ghbdtn" → "привет"
    converted := d.converter.EnToRu(text)
    if d.dictRu.Contains(converted) && !d.dictEn.Contains(text) {
        return true, converted
    }

    // Try RU→EN: "руддщ" → "hello"
    converted = d.converter.RuToEn(text)
    if d.dictEn.Contains(converted) && !d.dictRu.Contains(text) {
        return true, converted
    }

    return false, ""
}
```

## Test Cases

| Input | Expected Wrong | Expected Corrected |
|-------|----------------|-------------------|
| ghbdtn | true | привет |
| привет | false | "" |
| hello | false | "" |
| ab | false | "" (too short) |
| руддщ | true | hello |

## Files to Create

- `desktop/switcher/detector.go`
- `desktop/switcher/detector_test.go`

## Dependencies

- GO-006 (Layout Converter) - COMPLETED
- GO-008 (Dictionary Loader) - COMPLETED

## Completion Summary

Successfully implemented wrong layout detector with:
- `Detector` struct that holds config, converter, and both dictionaries
- `NewDetector(cfg *config.Config) (*Detector, error)` - Creates detector with loaded dictionaries
- `Check(text string) (wrong bool, corrected string)` - Detects wrong layout
- `detectScript(text string) string` - Helper to identify Latin vs Cyrillic text
- Respects `MinWordLength` from config
- Script detection prevents false positives on valid words

Algorithm:
1. Check text length >= MinWordLength
2. Detect script (Latin/Cyrillic/Mixed)
3. If Latin: try EN→RU conversion, check if result is in RU dictionary and original not in EN dictionary
4. If Cyrillic: try RU→EN conversion, check if result is in EN dictionary and original not in RU dictionary
5. Return detection result

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/switcher/detector.go`
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/switcher/detector_test.go`

## Verification

All tests pass:
```bash
cd desktop && go test ./switcher/...
# ok      github.com/johndolan615/wtfkey/desktop/switcher    0.484s
```

## Next Steps

- GO-010: Next task in sequence

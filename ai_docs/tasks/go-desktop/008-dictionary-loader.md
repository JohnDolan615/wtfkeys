# Task: Dictionary Loader

**ID:** GO-008
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** Low
**Status:** COMPLETED

## Description

Implement dictionary loading using Go embed for single-binary distribution.

## Acceptance Criteria

- [x] Use `//go:embed` to embed dictionary files
- [x] Load dictionary into memory on startup
- [x] `Contains(word)` returns true if word exists
- [x] Case-insensitive matching

## Implementation

```go
// dictionary/loader.go
package dictionary

import (
    "bufio"
    "embed"
    "strings"
)

//go:embed assets/dictionaries/*.txt
var dictFS embed.FS

type Dictionary struct {
    words map[string]bool
    lang  string
}

func Load(lang string) (*Dictionary, error) {
    path := "assets/dictionaries/" + lang + "_common.txt"
    file, err := dictFS.Open(path)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    d := &Dictionary{
        words: make(map[string]bool),
        lang:  lang,
    }

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        word := strings.ToLower(strings.TrimSpace(scanner.Text()))
        if word != "" && !strings.HasPrefix(word, "#") {
            d.words[word] = true
        }
    }

    return d, scanner.Err()
}

func (d *Dictionary) Contains(word string) bool {
    return d.words[strings.ToLower(word)]
}

func (d *Dictionary) Size() int {
    return len(d.words)
}
```

## Folder Structure

```
desktop/
└── dictionary/
    ├── loader.go
    └── assets/
        └── dictionaries/
            ├── ru_common.txt
            └── en_common.txt
```

## Files to Create

- `desktop/dictionary/loader.go`
- Move dictionary files to `desktop/dictionary/assets/dictionaries/`

## Dependencies

- GO-007 (Dictionary Files) - COMPLETED

## Notes

Using `embed.FS` ensures the dictionary is compiled into the binary - no external files needed at runtime.

## Completion Summary

Successfully implemented dictionary loader with:
- `//go:embed assets/dictionaries/*.txt` directive to embed files into binary
- `Load(lang string) (*Dictionary, error)` - Loads dictionary by language code
- `Contains(word string) bool` - Case-insensitive word lookup
- `Size() int` - Returns word count
- Skips blank lines and comment lines (starting with #)

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/dictionary/loader.go`

## Verification

Build verification completed successfully:
```bash
cd desktop && go build
```

## Next Steps

- GO-009: Implement wrong layout detector

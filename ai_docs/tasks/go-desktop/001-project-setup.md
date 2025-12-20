# Task: Go Project Setup

**ID:** GO-001
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** Low

## Description

Initialize Go module and project structure for the desktop application.

## Acceptance Criteria

- [x] Create `desktop/` directory
- [x] Initialize Go module: `go mod init github.com/johndolan615/wtfkey/desktop`
- [x] Create `main.go` with basic entry point
- [x] Create directory structure:
  - `config/`
  - `keyboard/`
  - `switcher/`
  - `dictionary/`
  - `ui/`
  - `assets/`
  - `layouts/`
- [x] Run `go mod tidy`
- [x] Verify `go build` works

## Tech Stack

- Go 1.22+
- Module path: `github.com/johndolan615/wtfkey/desktop`

## Implementation Steps

1. Create `desktop/` directory in project root
2. Run `cd desktop && go mod init github.com/johndolan615/wtfkey/desktop`
3. Create subdirectories
4. Create minimal `main.go`:
```go
package main

import "fmt"

var version = "dev"

func main() {
    fmt.Printf("WTFKey %s\n", version)
}
```
5. Run `go build` to verify

## Files to Create

- `desktop/go.mod`
- `desktop/main.go`

## Dependencies

None (this is the first task)

## Notes

Keep structure flat initially. Only add complexity when needed.

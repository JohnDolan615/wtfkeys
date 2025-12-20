# Task: GoReleaser Configuration

**ID:** REL-001
**Phase:** 4 - Release
**Priority:** Critical
**Estimated Complexity:** Medium

## Description

Configure GoReleaser for automated multi-platform builds and GitHub releases.

## Acceptance Criteria

- [ ] Build for Windows (amd64, arm64)
- [ ] Build for macOS (amd64, arm64)
- [ ] Build for Linux (amd64, arm64)
- [ ] Create zip archives
- [ ] Generate checksums
- [ ] Publish to GitHub Releases

## Configuration

```yaml
# desktop/.goreleaser.yaml
version: 2

project_name: wtfkey

before:
  hooks:
    - go mod tidy

builds:
  - id: wtfkey
    main: .
    binary: wtfkey
    env:
      - CGO_ENABLED=0
    goos:
      - windows
      - darwin
      - linux
    goarch:
      - amd64
      - arm64
    ldflags:
      - -s -w
      - -X main.version={{.Version}}
      - -X main.commit={{.ShortCommit}}
      - -X main.date={{.Date}}
    ignore:
      - goos: windows
        goarch: arm64  # Windows ARM64 not common yet

archives:
  - id: default
    format: zip
    name_template: >-
      {{ .ProjectName }}_
      {{- .Os }}_
      {{- .Arch }}
    files:
      - README.md
      - LICENSE

checksum:
  name_template: 'checksums.txt'

snapshot:
  name_template: "{{ incpatch .Version }}-next"

changelog:
  sort: asc
  filters:
    exclude:
      - '^docs:'
      - '^test:'
      - '^ci:'
      - Merge pull request
      - Merge branch

release:
  github:
    owner: johndolan615
    name: wtfkey
  draft: false
  prerelease: auto
  name_template: "v{{.Version}}"
```

## Local Testing

```bash
cd desktop

# Test build without release
goreleaser build --snapshot --clean

# Test full release (dry run)
goreleaser release --snapshot --clean --skip=publish
```

## Version Injection

```go
// main.go
var (
    version = "dev"
    commit  = "none"
    date    = "unknown"
)

func main() {
    // version available for display
}
```

## Files to Create

- `desktop/.goreleaser.yaml`

## Dependencies

- GO-001 (Project Setup)
- All GO-xxx tasks complete

## Notes

- Install GoReleaser: `go install github.com/goreleaser/goreleaser@latest`
- Requires GITHUB_TOKEN for publishing
- CGO_ENABLED=0 for pure Go builds (may need CGO for some platforms)

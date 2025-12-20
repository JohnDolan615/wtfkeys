# Task: GitHub Actions - Release Workflow

**ID:** REL-003
**Phase:** 4 - Release
**Priority:** Critical
**Estimated Complexity:** Medium

## Description

Create GitHub Actions workflow for automated releases using GoReleaser.

## Acceptance Criteria

- [ ] Trigger on version tags (v*)
- [ ] Run GoReleaser
- [ ] Publish to GitHub Releases
- [ ] Generate changelog from commits

## Workflow

```yaml
# .github/workflows/release.yml
name: Release

on:
  push:
    tags:
      - 'v*'

permissions:
  contents: write

jobs:
  release:
    name: Release
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.22'
          cache-dependency-path: desktop/go.sum

      - name: Run GoReleaser
        uses: goreleaser/goreleaser-action@v5
        with:
          distribution: goreleaser
          version: latest
          args: release --clean
          workdir: desktop
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

## Release Process

```bash
# 1. Update version in code (if needed)
# 2. Commit changes
git add .
git commit -m "Prepare release v1.0.0"

# 3. Create and push tag
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0

# 4. GitHub Actions will automatically:
#    - Build for all platforms
#    - Create GitHub Release
#    - Upload binaries
```

## Files to Create

- `.github/workflows/release.yml`

## Dependencies

- REL-001 (GoReleaser Configuration)
- REL-002 (GitHub Actions - Go)

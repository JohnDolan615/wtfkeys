# Task: GitHub Actions - Go Build & Test

**ID:** REL-002
**Phase:** 4 - Release
**Priority:** Critical
**Estimated Complexity:** Medium

## Description

Create GitHub Actions workflow for building and testing Go desktop app.

## Acceptance Criteria

- [ ] Run on push to main and PRs
- [ ] Test on multiple OS (ubuntu, macos, windows)
- [ ] Run go tests
- [ ] Run go vet and staticcheck
- [ ] Cache Go modules

## Workflow

```yaml
# .github/workflows/go.yml
name: Go

on:
  push:
    branches: [main]
    paths:
      - 'desktop/**'
      - '.github/workflows/go.yml'
  pull_request:
    branches: [main]
    paths:
      - 'desktop/**'

jobs:
  test:
    name: Test
    runs-on: ${{ matrix.os }}
    strategy:
      matrix:
        os: [ubuntu-latest, macos-latest, windows-latest]
        go-version: ['1.22']

    steps:
      - uses: actions/checkout@v4

      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: ${{ matrix.go-version }}
          cache-dependency-path: desktop/go.sum

      - name: Install dependencies
        working-directory: desktop
        run: go mod download

      - name: Vet
        working-directory: desktop
        run: go vet ./...

      - name: Test
        working-directory: desktop
        run: go test -v -race ./...

  lint:
    name: Lint
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.22'
          cache-dependency-path: desktop/go.sum

      - name: golangci-lint
        uses: golangci/golangci-lint-action@v4
        with:
          version: latest
          working-directory: desktop

  build:
    name: Build
    runs-on: ubuntu-latest
    needs: [test, lint]
    steps:
      - uses: actions/checkout@v4

      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.22'
          cache-dependency-path: desktop/go.sum

      - name: Build
        working-directory: desktop
        run: |
          GOOS=linux GOARCH=amd64 go build -o wtfkey-linux
          GOOS=darwin GOARCH=amd64 go build -o wtfkey-darwin
          GOOS=windows GOARCH=amd64 go build -o wtfkey.exe

      - name: Upload artifacts
        uses: actions/upload-artifact@v4
        with:
          name: binaries
          path: |
            desktop/wtfkey-*
            desktop/wtfkey.exe
```

## Files to Create

- `.github/workflows/go.yml`

## Dependencies

- GO-001 (Project Setup)

# Task: GitHub Actions - Rails CI

**ID:** REL-004
**Phase:** 4 - Release
**Priority:** High
**Estimated Complexity:** Medium

## Description

Create GitHub Actions workflow for Rails tests and linting.

## Acceptance Criteria

- [ ] Run on push to main and PRs
- [ ] Run RuboCop linting
- [ ] Run Rails tests
- [ ] Run Brakeman security scan
- [ ] Cache bundler gems

## Workflow

```yaml
# .github/workflows/rails.yml
name: Rails CI

on:
  push:
    branches: [main]
    paths:
      - 'Gemfile*'
      - 'app/**'
      - 'config/**'
      - 'db/**'
      - 'lib/**'
      - 'test/**'
      - '.github/workflows/rails.yml'
  pull_request:
    branches: [main]

jobs:
  lint:
    name: Lint
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Setup Ruby
        uses: ruby/setup-ruby@v1
        with:
          ruby-version: '3.4'
          bundler-cache: true

      - name: RuboCop
        run: bin/rubocop

  security:
    name: Security
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Setup Ruby
        uses: ruby/setup-ruby@v1
        with:
          ruby-version: '3.4'
          bundler-cache: true

      - name: Brakeman
        run: bin/brakeman --quiet --no-pager

      - name: Bundle Audit
        run: bin/bundler-audit --update

  test:
    name: Test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Setup Ruby
        uses: ruby/setup-ruby@v1
        with:
          ruby-version: '3.4'
          bundler-cache: true

      - name: Setup database
        run: |
          bin/rails db:create
          bin/rails db:schema:load

      - name: Run tests
        run: bin/rails test

      - name: Run system tests
        run: bin/rails test:system
        env:
          RAILS_ENV: test
```

## Files to Create

- `.github/workflows/rails.yml`

## Dependencies

- RAILS-001 (Rails Setup)

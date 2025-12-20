# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

WTFKey is a Rails 8.1 application using Ruby 3.4.7.

## Common Commands

### Development
- `bin/setup` - Install dependencies and prepare database (starts server after)
- `bin/setup --skip-server` - Setup without starting server
- `bin/setup --reset` - Reset database to fresh state
- `bin/dev` - Start development server
- `bin/rails console` - Start Rails console

### Testing
- `bin/rails test` - Run unit/integration tests
- `bin/rails test:system` - Run system tests (Capybara/Selenium)
- `bin/rails test test/models/user_test.rb` - Run a single test file
- `bin/rails test test/models/user_test.rb:10` - Run test at specific line

### Linting & Security
- `bin/rubocop` - Run Ruby style linter (uses Rails Omakase style)
- `bin/rubocop -a` - Auto-fix linting issues
- `bin/brakeman --quiet --no-pager` - Security analysis
- `bin/bundler-audit` - Audit gems for vulnerabilities
- `bin/importmap audit` - Audit importmap for vulnerabilities

### Full CI Suite
- `bin/ci` - Run complete CI pipeline (setup, lint, security, tests)

## Architecture

- **Database**: SQLite3 (stored in `storage/`)
- **Asset Pipeline**: Propshaft
- **JavaScript**: Import maps with Hotwire (Turbo + Stimulus)
- **Background Jobs**: Solid Queue
- **Caching**: Solid Cache
- **WebSockets**: Solid Cable
- **Deployment**: Kamal (Docker-based)

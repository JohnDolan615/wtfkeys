# Task: Rails Project Setup

**ID:** RAILS-001
**Phase:** 3 - Landing
**Priority:** Critical
**Estimated Complexity:** Low

## Description

Initialize Rails 8 application for the landing page. Note: This project is already initialized as a Rails 8.1 app in the root directory.

## Acceptance Criteria

- [ ] Verify Rails 8.x is installed
- [ ] Verify SQLite3 database configuration
- [ ] Verify Propshaft asset pipeline
- [ ] Verify Importmap JavaScript
- [ ] Verify Tailwind CSS setup
- [ ] Run `bin/setup` successfully
- [ ] Run `bin/rails test` passes

## Current Stack (from CLAUDE.md)

| Component | Technology |
|-----------|------------|
| Framework | Rails 8.1 |
| Ruby | 3.4.7 |
| Database | SQLite3 |
| Assets | Propshaft + Importmap |
| Background | SolidQueue |
| Cache | SolidCache |
| WebSockets | SolidCable |

## Verification Steps

```bash
# Check Rails version
bin/rails --version

# Setup project
bin/setup --skip-server

# Run tests
bin/rails test

# Start server
bin/dev
```

## Add Tailwind CSS (if not present)

```bash
# Add tailwind-rails gem
bundle add tailwindcss-rails
bin/rails tailwindcss:install
```

## Files to Verify

- `Gemfile` - Rails 8.x, sqlite3, tailwindcss-rails
- `config/database.yml` - SQLite configuration
- `config/importmap.rb` - Importmap config
- `app/views/layouts/application.html.erb` - Tailwind includes

## Dependencies

None (this is the first Rails task)

## Notes

The project root IS the Rails app (not a separate `site/` directory as in PRD). Adapt accordingly.

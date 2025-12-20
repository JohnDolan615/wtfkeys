# Task: Release Model & Migration

**ID:** RAILS-003
**Phase:** 3 - Landing
**Priority:** Critical
**Estimated Complexity:** Low

## Description

Create Release model to store changelog/release notes.

## Acceptance Criteria

- [ ] Create releases table migration
- [ ] Create Release model with validations
- [ ] Version uniqueness constraint
- [ ] Changelog stored as markdown
- [ ] `latest` scope for recent releases
- [ ] `changelog_html` method for rendering

## Migration

```bash
bin/rails generate model Release version:string changelog_md:text released_at:datetime
```

```ruby
# db/migrate/XXXXXX_create_releases.rb
class CreateReleases < ActiveRecord::Migration[8.0]
  def change
    create_table :releases do |t|
      t.string :version, null: false
      t.text :changelog_md, null: false
      t.datetime :released_at, null: false
      t.timestamps
    end

    add_index :releases, :version, unique: true
    add_index :releases, :released_at
  end
end
```

## Model

```ruby
# app/models/release.rb
class Release < ApplicationRecord
  validates :version, presence: true, uniqueness: true
  validates :changelog_md, presence: true
  validates :released_at, presence: true

  default_scope { order(released_at: :desc) }

  scope :latest, ->(n = 1) { limit(n) }

  def changelog_html
    Rails.cache.fetch("release/#{id}/changelog_html", expires_in: 1.hour) do
      # Simple markdown parsing (or use redcarpet gem)
      simple_markdown_to_html(changelog_md)
    end
  end

  private

  def simple_markdown_to_html(md)
    md.gsub(/^## (.+)$/, '<h2 class="text-xl font-bold mt-4 mb-2">\1</h2>')
      .gsub(/^### (.+)$/, '<h3 class="text-lg font-semibold mt-3 mb-1">\1</h3>')
      .gsub(/^- (.+)$/, '<li class="ml-4">\1</li>')
      .gsub(/\n\n/, '</p><p class="my-2">')
      .then { |html| "<p class=\"my-2\">#{html}</p>" }
  end
end
```

## Seeds

```ruby
# db/seeds.rb
Release.find_or_create_by!(version: "1.0.0") do |r|
  r.changelog_md = <<~MD
    ## 1.0.0 — Initial Release

    - Keyboard layout detection (RU ↔ EN)
    - Popup and hotkey replacement modes
    - Windows, macOS, Linux support
    - Application exclusions
    - System tray integration
  MD
  r.released_at = Time.current
end
```

## Commands

```bash
bin/rails generate model Release version:string changelog_md:text released_at:datetime
bin/rails db:migrate
bin/rails db:seed
```

## Files to Create

- `db/migrate/XXXXXX_create_releases.rb`
- `app/models/release.rb`
- `test/models/release_test.rb`
- Update `db/seeds.rb`

## Dependencies

- RAILS-001 (Rails Setup)

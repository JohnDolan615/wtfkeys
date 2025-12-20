# Task: Download Model & Migration

**ID:** RAILS-002
**Phase:** 3 - Landing
**Priority:** Critical
**Estimated Complexity:** Low

## Description

Create Download model to track download statistics.

## Acceptance Criteria

- [ ] Create downloads table migration
- [ ] Create Download model with validations
- [ ] Platform enum (windows, macos, linux)
- [ ] IP hash for uniqueness (privacy-safe)
- [ ] Class methods: `total_count`, `by_platform`, `track!`

## Migration

```bash
bin/rails generate model Download platform:integer version:string ip_hash:string:limit{16}
```

```ruby
# db/migrate/XXXXXX_create_downloads.rb
class CreateDownloads < ActiveRecord::Migration[8.0]
  def change
    create_table :downloads do |t|
      t.integer :platform, null: false
      t.string :version, null: false
      t.string :ip_hash, limit: 16
      t.datetime :created_at, null: false
    end

    add_index :downloads, :created_at
    add_index :downloads, :platform
  end
end
```

## Model

```ruby
# app/models/download.rb
class Download < ApplicationRecord
  enum :platform, { windows: 0, macos: 1, linux: 2 }

  validates :platform, presence: true
  validates :version, presence: true

  def self.track!(platform:, version:, request:)
    create!(
      platform: platform,
      version: version,
      ip_hash: Digest::SHA256.hexdigest(request.remote_ip)[0..15]
    )
  end

  def self.total_count
    Rails.cache.fetch("downloads/total", expires_in: 5.minutes) { count }
  end

  def self.by_platform
    Rails.cache.fetch("downloads/by_platform", expires_in: 5.minutes) do
      group(:platform).count
    end
  end
end
```

## Commands

```bash
bin/rails generate model Download platform:integer version:string ip_hash:string
bin/rails db:migrate
```

## Files to Create

- `db/migrate/XXXXXX_create_downloads.rb`
- `app/models/download.rb`
- `test/models/download_test.rb`

## Dependencies

- RAILS-001 (Rails Setup)

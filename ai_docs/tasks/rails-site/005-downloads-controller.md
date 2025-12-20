# Task: Downloads Controller

**ID:** RAILS-005
**Phase:** 3 - Landing
**Priority:** Critical
**Estimated Complexity:** Low

## Description

Create DownloadsController to track downloads and redirect to GitHub releases.

## Acceptance Criteria

- [ ] `create` action tracks download
- [ ] Redirects to GitHub release URL
- [ ] Supports platforms: windows, macos, linux
- [ ] Handles invalid platform gracefully

## Implementation

```ruby
# app/controllers/downloads_controller.rb
class DownloadsController < ApplicationController
  GITHUB_BASE = "https://github.com/johndolan615/wtfkey/releases/latest/download"

  PLATFORM_FILES = {
    "windows" => "wtfkey_windows_amd64.zip",
    "macos" => "wtfkey_darwin_amd64.zip",
    "linux" => "wtfkey_linux_amd64.zip"
  }.freeze

  def create
    platform = params[:platform]

    unless PLATFORM_FILES.key?(platform)
      redirect_to root_path, alert: "Unknown platform"
      return
    end

    Download.track!(
      platform: platform,
      version: Release.latest.first&.version || "1.0.0",
      request: request
    )

    redirect_to release_url(platform), allow_other_host: true
  end

  private

  def release_url(platform)
    "#{GITHUB_BASE}/#{PLATFORM_FILES[platform]}"
  end
end
```

## Routes

```ruby
# config/routes.rb (add)
post "download/:platform", to: "downloads#create", as: :download
```

## Files to Create

- `app/controllers/downloads_controller.rb`
- Update `config/routes.rb`
- `test/controllers/downloads_controller_test.rb`

## Dependencies

- RAILS-002 (Download Model)
- RAILS-003 (Release Model)

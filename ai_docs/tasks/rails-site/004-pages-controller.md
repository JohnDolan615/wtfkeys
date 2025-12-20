# Task: Pages Controller

**ID:** RAILS-004
**Phase:** 3 - Landing
**Priority:** Critical
**Estimated Complexity:** Low

## Description

Create PagesController for static pages (home, faq).

## Acceptance Criteria

- [ ] `home` action - landing page with downloads, releases
- [ ] `faq` action - FAQ page
- [ ] Load download count for home
- [ ] Load latest releases for home

## Implementation

```ruby
# app/controllers/pages_controller.rb
class PagesController < ApplicationController
  def home
    @download_count = Download.total_count
    @latest_releases = Release.latest(5)
  end

  def faq
    # FAQ content in view partial
  end
end
```

## Routes

```ruby
# config/routes.rb
Rails.application.routes.draw do
  root "pages#home"
  get "faq", to: "pages#faq"

  # Health check (already exists)
  get "up", to: "rails/health#show", as: :rails_health_check
end
```

## Commands

```bash
bin/rails generate controller Pages home faq --skip-routes
```

## Files to Create

- `app/controllers/pages_controller.rb`
- `app/views/pages/home.html.erb`
- `app/views/pages/faq.html.erb`
- Update `config/routes.rb`

## Dependencies

- RAILS-002 (Download Model)
- RAILS-003 (Release Model)

# Task: Hero Section

**ID:** RAILS-008
**Phase:** 3 - Landing
**Priority:** Critical
**Estimated Complexity:** Low

## Description

Create hero section with title, subtitle, and download buttons.

## Acceptance Criteria

- [ ] Large title "WTFKey"
- [ ] Subtitle explaining the product
- [ ] Primary download button (auto-detects OS)
- [ ] Secondary buttons for other platforms
- [ ] Download counter display

## Implementation

```erb
<%# app/views/pages/_hero.html.erb %>
<section class="text-center py-20 px-4">
  <h1 class="text-5xl md:text-6xl font-bold mb-4">
    WTFKey
  </h1>

  <p class="text-xl md:text-2xl text-gray-600 mb-2">
    Забыл переключить раскладку? Не проблема.
  </p>

  <p class="text-lg text-gray-500 mb-8">
    Cross-platform keyboard layout auto-switcher
  </p>

  <%= render "pages/download_buttons" %>

  <p class="mt-6 text-sm text-gray-500">
    <%= number_with_delimiter(@download_count) %> downloads
  </p>
</section>
```

## Home View

```erb
<%# app/views/pages/home.html.erb %>
<%= render "hero" %>
<%= render "demo" %>
<%= render "features" %>
<%= render "recent_releases" %>
<%= render "faq_preview" %>
```

## Files to Create

- `app/views/pages/_hero.html.erb`
- Update `app/views/pages/home.html.erb`

## Dependencies

- RAILS-007 (Layout Template)
- RAILS-004 (Pages Controller)

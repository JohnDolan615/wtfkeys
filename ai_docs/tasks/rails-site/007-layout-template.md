# Task: Application Layout Template

**ID:** RAILS-007
**Phase:** 3 - Landing
**Priority:** Critical
**Estimated Complexity:** Low

## Description

Create main application layout with header, footer, and meta tags.

## Acceptance Criteria

- [ ] Responsive header with logo and nav
- [ ] Footer with GitHub link and copyright
- [ ] SEO meta tags
- [ ] Tailwind CSS integration
- [ ] Flash messages display

## Implementation

```erb
<%# app/views/layouts/application.html.erb %>
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title><%= content_for(:title) || "WTFKey — Keyboard Layout Switcher" %></title>
  <meta name="description" content="Cross-platform keyboard layout auto-switcher. Open source, no telemetry.">
  <meta name="keywords" content="keyboard, layout, switcher, russian, english, punto">

  <!-- Open Graph -->
  <meta property="og:title" content="WTFKey">
  <meta property="og:description" content="Cross-platform keyboard layout auto-switcher">
  <meta property="og:type" content="website">
  <meta property="og:url" content="https://wtfkey.com">

  <%= stylesheet_link_tag "tailwind", "inter-font", "data-turbo-track": "reload" %>
  <%= stylesheet_link_tag "application", "data-turbo-track": "reload" %>
  <%= javascript_importmap_tags %>
</head>
<body class="bg-white text-gray-900 min-h-screen flex flex-col">
  <%= render "shared/header" %>

  <% if flash[:notice] %>
    <div class="bg-green-100 border-l-4 border-green-500 text-green-700 p-4" role="alert">
      <%= flash[:notice] %>
    </div>
  <% end %>

  <% if flash[:alert] %>
    <div class="bg-red-100 border-l-4 border-red-500 text-red-700 p-4" role="alert">
      <%= flash[:alert] %>
    </div>
  <% end %>

  <main class="flex-grow">
    <%= yield %>
  </main>

  <%= render "shared/footer" %>
</body>
</html>
```

## Header Partial

```erb
<%# app/views/shared/_header.html.erb %>
<header class="border-b border-gray-200">
  <div class="max-w-5xl mx-auto px-4 py-4 flex justify-between items-center">
    <%= link_to root_path, class: "text-xl font-bold" do %>
      WTFKey
    <% end %>

    <nav class="flex items-center gap-6">
      <%= link_to "Changelog", changelog_path, class: "text-gray-600 hover:text-gray-900" %>
      <%= link_to "FAQ", faq_path, class: "text-gray-600 hover:text-gray-900" %>
      <a href="https://github.com/johndolan615/wtfkey"
         target="_blank"
         class="text-gray-600 hover:text-gray-900">
        GitHub
      </a>
    </nav>
  </div>
</header>
```

## Footer Partial

```erb
<%# app/views/shared/_footer.html.erb %>
<footer class="border-t border-gray-200 mt-12">
  <div class="max-w-5xl mx-auto px-4 py-8 text-center text-gray-500 text-sm">
    <p>
      <a href="https://github.com/johndolan615/wtfkey" class="hover:text-gray-700">
        WTFKey
      </a>
      — Open source keyboard layout switcher
    </p>
    <p class="mt-2">
      License:
      <a href="https://polyformproject.org/licenses/noncommercial/1.0.0/"
         class="hover:text-gray-700">
        PolyForm Noncommercial 1.0.0
      </a>
    </p>
  </div>
</footer>
```

## Files to Create/Modify

- `app/views/layouts/application.html.erb`
- `app/views/shared/_header.html.erb`
- `app/views/shared/_footer.html.erb`

## Dependencies

- RAILS-001 (Rails Setup with Tailwind)

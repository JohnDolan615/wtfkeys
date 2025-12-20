# Task: Releases Controller (Changelog)

**ID:** RAILS-006
**Phase:** 3 - Landing
**Priority:** Medium
**Estimated Complexity:** Low

## Description

Create ReleasesController for changelog page.

## Acceptance Criteria

- [ ] `index` action shows all releases
- [ ] Ordered by release date (newest first)
- [ ] Renders markdown changelog as HTML

## Implementation

```ruby
# app/controllers/releases_controller.rb
class ReleasesController < ApplicationController
  def index
    @releases = Release.all
  end
end
```

## Routes

```ruby
# config/routes.rb (add)
get "changelog", to: "releases#index"
```

## View

```erb
<%# app/views/releases/index.html.erb %>
<div class="max-w-3xl mx-auto py-12 px-4">
  <h1 class="text-4xl font-bold mb-8">Changelog</h1>

  <% @releases.each do |release| %>
    <article class="mb-8 pb-8 border-b border-gray-200">
      <h2 class="text-2xl font-bold mb-2">
        v<%= release.version %>
        <span class="text-sm font-normal text-gray-500 ml-2">
          <%= release.released_at.strftime("%B %d, %Y") %>
        </span>
      </h2>

      <div class="prose">
        <%= raw release.changelog_html %>
      </div>
    </article>
  <% end %>

  <% if @releases.empty? %>
    <p class="text-gray-500">No releases yet.</p>
  <% end %>
</div>
```

## Files to Create

- `app/controllers/releases_controller.rb`
- `app/views/releases/index.html.erb`
- Update `config/routes.rb`

## Dependencies

- RAILS-003 (Release Model)

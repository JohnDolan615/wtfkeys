# Task: Recent Releases Section

**ID:** RAILS-013
**Phase:** 3 - Landing
**Priority:** Low
**Estimated Complexity:** Low

## Description

Show last 3 releases on homepage with link to full changelog.

## Acceptance Criteria

- [ ] Display latest 3 releases
- [ ] Show version number and date
- [ ] Brief changelog excerpt
- [ ] Link to full changelog page

## Implementation

```erb
<%# app/views/pages/_recent_releases.html.erb %>
<section class="py-16 px-4">
  <div class="max-w-3xl mx-auto">
    <h2 class="text-3xl font-bold text-center mb-8">
      Recent Releases
    </h2>

    <% if @latest_releases.any? %>
      <div class="space-y-6">
        <% @latest_releases.first(3).each do |release| %>
          <div class="border border-gray-200 rounded-lg p-6">
            <div class="flex justify-between items-start mb-2">
              <h3 class="text-xl font-semibold">
                v<%= release.version %>
              </h3>
              <span class="text-sm text-gray-500">
                <%= release.released_at.strftime("%b %d, %Y") %>
              </span>
            </div>

            <div class="text-gray-600 text-sm line-clamp-3">
              <%= truncate(release.changelog_md, length: 200) %>
            </div>
          </div>
        <% end %>
      </div>

      <div class="text-center mt-8">
        <%= link_to "View full changelog →",
            changelog_path,
            class: "text-blue-600 hover:text-blue-800" %>
      </div>
    <% else %>
      <p class="text-center text-gray-500">
        No releases yet. Stay tuned!
      </p>
    <% end %>
  </div>
</section>
```

## Files to Create

- `app/views/pages/_recent_releases.html.erb`

## Dependencies

- RAILS-003 (Release Model)
- RAILS-004 (Pages Controller)

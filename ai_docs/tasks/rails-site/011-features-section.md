# Task: Features Section

**ID:** RAILS-011
**Phase:** 3 - Landing
**Priority:** Medium
**Estimated Complexity:** Low

## Description

Create features section highlighting WTFKey advantages.

## Acceptance Criteria

- [ ] Grid layout with 4-6 feature cards
- [ ] Icon + title + description per feature
- [ ] Responsive (2 columns on mobile, 3 on desktop)

## Implementation

```erb
<%# app/views/pages/_features.html.erb %>
<section class="py-16 px-4">
  <div class="max-w-5xl mx-auto">
    <h2 class="text-3xl font-bold text-center mb-12">
      Features
    </h2>

    <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-8">
      <%= render "pages/feature_card",
          icon: "🌍",
          title: "Cross-platform",
          description: "Works on Windows, macOS, and Linux. Same experience everywhere." %>

      <%= render "pages/feature_card",
          icon: "🔒",
          title: "Zero telemetry",
          description: "No data collection. No analytics. Your typing stays private." %>

      <%= render "pages/feature_card",
          icon: "⚡",
          title: "Instant detection",
          description: "Sub-10ms latency. You won't even notice it running." %>

      <%= render "pages/feature_card",
          icon: "📦",
          title: "Minimal footprint",
          description: "~10MB binary, <30MB RAM. No bloatware, no ads." %>

      <%= render "pages/feature_card",
          icon: "🛠",
          title: "Configurable",
          description: "Popup, hotkey, or auto mode. Exclude apps. Customize everything." %>

      <%= render "pages/feature_card",
          icon: "📖",
          title: "Open source",
          description: "Source code available for review. Transparent and trustworthy." %>
    </div>
  </div>
</section>
```

## Feature Card Partial

```erb
<%# app/views/pages/_feature_card.html.erb %>
<div class="text-center p-6 rounded-lg hover:bg-gray-50 transition-colors">
  <div class="text-4xl mb-4">
    <%= icon %>
  </div>

  <h3 class="text-xl font-semibold mb-2">
    <%= title %>
  </h3>

  <p class="text-gray-600">
    <%= description %>
  </p>
</div>
```

## Files to Create

- `app/views/pages/_features.html.erb`
- `app/views/pages/_feature_card.html.erb`

## Dependencies

- RAILS-007 (Layout Template)

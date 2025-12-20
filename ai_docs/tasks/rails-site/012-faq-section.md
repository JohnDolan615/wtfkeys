# Task: FAQ Section

**ID:** RAILS-012
**Phase:** 3 - Landing
**Priority:** Medium
**Estimated Complexity:** Medium

## Description

Create FAQ section with accordion (collapsible) items using Stimulus.

## Acceptance Criteria

- [ ] Accordion with 5+ FAQ items
- [ ] Click to expand/collapse
- [ ] Only one item open at a time (optional)
- [ ] Smooth animation
- [ ] Works without JavaScript (progressive enhancement)

## Implementation

```erb
<%# app/views/pages/_faq.html.erb %>
<section class="py-16 px-4 bg-gray-50" id="faq">
  <div class="max-w-2xl mx-auto">
    <h2 class="text-3xl font-bold text-center mb-8">
      FAQ
    </h2>

    <div data-controller="accordion" class="space-y-4">
      <%= render "pages/faq_item",
          question: "How do I install WTFKey?",
          answer: "Download the archive for your OS, extract it, and run WTFKey. On macOS, you'll need to grant Accessibility permission in System Preferences → Security & Privacy → Privacy → Accessibility." %>

      <%= render "pages/faq_item",
          question: "Is it safe to use?",
          answer: "Yes. WTFKey is open source with no telemetry or data collection. The source code is available on GitHub for anyone to audit." %>

      <%= render "pages/faq_item",
          question: "Where is the config file?",
          answer: "Windows: %APPDATA%\\WTFKey\\config.yaml<br>macOS: ~/Library/Application Support/WTFKey/config.yaml<br>Linux: ~/.config/wtfkey/config.yaml" %>

      <%= render "pages/faq_item",
          question: "Can I add more languages?",
          answer: "Currently WTFKey supports Russian ↔ English. More language pairs will be added in future versions." %>

      <%= render "pages/faq_item",
          question: "How do I exclude an app?",
          answer: "Open Settings from the system tray menu, go to Exclusions tab, and add the application name (e.g., 'Code.exe' for VSCode)." %>

      <%= render "pages/faq_item",
          question: "What's the license?",
          answer: "WTFKey uses the PolyForm Noncommercial 1.0.0 license. You can use it freely for personal/noncommercial purposes. Commercial use requires a separate license." %>
    </div>

    <div class="text-center mt-8">
      <%= link_to "More questions?", faq_path, class: "text-blue-600 hover:text-blue-800" %>
    </div>
  </div>
</section>
```

## FAQ Item Partial

```erb
<%# app/views/pages/_faq_item.html.erb %>
<div class="border border-gray-200 rounded-lg bg-white" data-accordion-target="item">
  <button
    class="w-full text-left px-6 py-4 font-medium flex justify-between items-center"
    data-action="click->accordion#toggle"
    aria-expanded="false">
    <%= question %>
    <span class="transform transition-transform" data-accordion-target="icon">
      <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/>
      </svg>
    </span>
  </button>

  <div
    class="px-6 pb-4 hidden"
    data-accordion-target="content">
    <p class="text-gray-600">
      <%= raw answer %>
    </p>
  </div>
</div>
```

## Stimulus Controller

```javascript
// app/javascript/controllers/accordion_controller.js
import { Controller } from "@hotwired/stimulus"

export default class extends Controller {
  static targets = ["item", "content", "icon"]

  toggle(event) {
    const button = event.currentTarget
    const item = button.closest("[data-accordion-target='item']")
    const content = item.querySelector("[data-accordion-target='content']")
    const icon = item.querySelector("[data-accordion-target='icon']")

    const isOpen = !content.classList.contains("hidden")

    // Close all (optional - single open mode)
    this.contentTargets.forEach(c => c.classList.add("hidden"))
    this.iconTargets.forEach(i => i.classList.remove("rotate-180"))

    // Toggle clicked item
    if (!isOpen) {
      content.classList.remove("hidden")
      icon.classList.add("rotate-180")
      button.setAttribute("aria-expanded", "true")
    } else {
      button.setAttribute("aria-expanded", "false")
    }
  }
}
```

## Files to Create

- `app/views/pages/_faq.html.erb`
- `app/views/pages/_faq_item.html.erb`
- `app/javascript/controllers/accordion_controller.js`

## Dependencies

- RAILS-007 (Layout Template)

# Task: Download Buttons

**ID:** RAILS-009
**Phase:** 3 - Landing
**Priority:** Critical
**Estimated Complexity:** Medium

## Description

Create download buttons with auto-detection of user's OS.

## Acceptance Criteria

- [ ] Main button shows detected platform
- [ ] Secondary buttons for other platforms
- [ ] Stimulus controller for OS detection
- [ ] Links POST to downloads controller

## Implementation

```erb
<%# app/views/pages/_download_buttons.html.erb %>
<div data-controller="platform-detector" class="flex flex-col items-center gap-4">
  <!-- Main download button (changes based on detected OS) -->
  <%= button_to download_path("windows"),
      method: :post,
      class: "bg-blue-600 hover:bg-blue-700 text-white px-8 py-3 rounded-lg text-lg font-medium transition-colors",
      data: { platform_detector_target: "mainButton" } do %>
    Download for Windows
  <% end %>

  <!-- Platform links -->
  <div class="flex flex-wrap justify-center gap-4 text-sm">
    <%= button_to "Windows", download_path("windows"),
        method: :post,
        class: "text-gray-600 hover:text-blue-600 transition-colors",
        data: { platform_detector_target: "windowsLink" } %>

    <%= button_to "macOS", download_path("macos"),
        method: :post,
        class: "text-gray-600 hover:text-blue-600 transition-colors",
        data: { platform_detector_target: "macosLink" } %>

    <%= button_to "Linux", download_path("linux"),
        method: :post,
        class: "text-gray-600 hover:text-blue-600 transition-colors",
        data: { platform_detector_target: "linuxLink" } %>
  </div>

  <!-- GitHub link -->
  <a href="https://github.com/johndolan615/wtfkey"
     class="text-gray-500 hover:text-gray-700 text-sm mt-2">
    View source on GitHub →
  </a>
</div>
```

## Stimulus Controller

```javascript
// app/javascript/controllers/platform_detector_controller.js
import { Controller } from "@hotwired/stimulus"

export default class extends Controller {
  static targets = ["mainButton", "windowsLink", "macosLink", "linuxLink"]

  connect() {
    const platform = this.detectPlatform()
    this.updateButton(platform)
    this.highlightLink(platform)
  }

  detectPlatform() {
    const ua = navigator.userAgent.toLowerCase()
    if (ua.includes("win")) return "windows"
    if (ua.includes("mac")) return "macos"
    if (ua.includes("linux")) return "linux"
    return "windows" // default
  }

  updateButton(platform) {
    const labels = {
      windows: "Download for Windows",
      macos: "Download for macOS",
      linux: "Download for Linux"
    }

    if (this.hasMainButtonTarget) {
      const btn = this.mainButtonTarget
      // Update button text
      btn.textContent = labels[platform]
      // Update form action
      const form = btn.closest("form")
      if (form) {
        form.action = `/download/${platform}`
      }
    }
  }

  highlightLink(platform) {
    const targetMap = {
      windows: this.windowsLinkTarget,
      macos: this.macosLinkTarget,
      linux: this.linuxLinkTarget
    }

    Object.entries(targetMap).forEach(([p, link]) => {
      if (link) {
        if (p === platform) {
          link.classList.add("font-bold", "text-blue-600")
        }
      }
    })
  }
}
```

## Register Controller

```javascript
// app/javascript/controllers/index.js
import PlatformDetectorController from "./platform_detector_controller"
application.register("platform-detector", PlatformDetectorController)
```

## Files to Create

- `app/views/pages/_download_buttons.html.erb`
- `app/javascript/controllers/platform_detector_controller.js`

## Dependencies

- RAILS-005 (Downloads Controller)
- RAILS-008 (Hero Section)

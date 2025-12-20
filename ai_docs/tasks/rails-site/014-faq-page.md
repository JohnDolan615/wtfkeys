# Task: Full FAQ Page

**ID:** RAILS-014
**Phase:** 3 - Landing
**Priority:** Low
**Estimated Complexity:** Low

## Description

Create dedicated FAQ page with more questions than homepage preview.

## Acceptance Criteria

- [ ] Full FAQ page at /faq
- [ ] All FAQ questions (more than homepage)
- [ ] Same accordion functionality
- [ ] Back to home link

## Implementation

```erb
<%# app/views/pages/faq.html.erb %>
<% content_for :title, "FAQ — WTFKey" %>

<div class="py-12 px-4">
  <div class="max-w-2xl mx-auto">
    <h1 class="text-4xl font-bold text-center mb-8">
      Frequently Asked Questions
    </h1>

    <div data-controller="accordion" class="space-y-4">
      <!-- Installation -->
      <h2 class="text-xl font-semibold mt-8 mb-4">Installation</h2>

      <%= render "pages/faq_item",
          question: "How do I install WTFKey on Windows?",
          answer: "Download wtfkey_windows_amd64.zip, extract it, and run wtfkey.exe. You can add it to startup for automatic launch." %>

      <%= render "pages/faq_item",
          question: "How do I install WTFKey on macOS?",
          answer: "Download wtfkey_darwin_amd64.zip, extract it, and move WTFKey.app to Applications. On first launch, grant Accessibility permission in System Preferences → Security & Privacy → Privacy → Accessibility." %>

      <%= render "pages/faq_item",
          question: "How do I install WTFKey on Linux?",
          answer: "Download wtfkey_linux_amd64.zip, extract it, and run ./wtfkey. For X11, no special permissions needed. For Wayland, you may need to add yourself to the 'input' group." %>

      <!-- Usage -->
      <h2 class="text-xl font-semibold mt-8 mb-4">Usage</h2>

      <%= render "pages/faq_item",
          question: "How does WTFKey work?",
          answer: "WTFKey monitors your keyboard input. When you finish typing a word, it checks if the word looks like it was typed in the wrong layout. If so, it offers to replace it." %>

      <%= render "pages/faq_item",
          question: "What are the different modes?",
          answer: "<strong>Popup mode:</strong> Shows a popup asking to confirm replacement.<br><strong>Hotkey mode:</strong> Press Ctrl+Shift+S to replace the last word.<br><strong>Auto mode:</strong> Automatically replaces without confirmation (use with caution)." %>

      <%= render "pages/faq_item",
          question: "How do I change the hotkey?",
          answer: "Open Settings from the system tray, go to Behavior tab, and change the Hotkey field. Format: Ctrl+Shift+Key." %>

      <!-- Configuration -->
      <h2 class="text-xl font-semibold mt-8 mb-4">Configuration</h2>

      <%= render "pages/faq_item",
          question: "Where is the config file?",
          answer: "<strong>Windows:</strong> %APPDATA%\\WTFKey\\config.yaml<br><strong>macOS:</strong> ~/Library/Application Support/WTFKey/config.yaml<br><strong>Linux:</strong> ~/.config/wtfkey/config.yaml" %>

      <%= render "pages/faq_item",
          question: "How do I exclude an application?",
          answer: "Open Settings → Exclusions tab → Add the process name (e.g., 'Code.exe', 'Terminal.app'). By default, code editors and terminals are excluded." %>

      <!-- Security & Privacy -->
      <h2 class="text-xl font-semibold mt-8 mb-4">Security & Privacy</h2>

      <%= render "pages/faq_item",
          question: "Does WTFKey collect any data?",
          answer: "No. WTFKey has zero telemetry. Nothing is sent to any server. All processing happens locally on your machine." %>

      <%= render "pages/faq_item",
          question: "Is WTFKey a keylogger?",
          answer: "WTFKey processes keyboard input locally to detect layout mistakes. It does not store, log, or transmit your keystrokes. The source code is open for audit." %>

      <%= render "pages/faq_item",
          question: "What's the license?",
          answer: "WTFKey uses the PolyForm Noncommercial 1.0.0 license. Free for personal/noncommercial use. Commercial use requires a separate license agreement." %>
    </div>

    <div class="text-center mt-12">
      <%= link_to "← Back to home", root_path, class: "text-blue-600 hover:text-blue-800" %>
    </div>
  </div>
</div>
```

## Files to Modify

- `app/views/pages/faq.html.erb`

## Dependencies

- RAILS-012 (FAQ Section)

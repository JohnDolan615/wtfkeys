# Task: Demo Section

**ID:** RAILS-010
**Phase:** 3 - Landing
**Priority:** Medium
**Estimated Complexity:** Low

## Description

Create demo section with animated GIF showing how WTFKey works.

## Acceptance Criteria

- [ ] Animated GIF demonstrating the problem/solution
- [ ] Caption explaining the demo
- [ ] Responsive image sizing

## Implementation

```erb
<%# app/views/pages/_demo.html.erb %>
<section class="py-16 px-4 bg-gray-50">
  <div class="max-w-3xl mx-auto text-center">
    <h2 class="text-3xl font-bold mb-4">
      How it works
    </h2>

    <p class="text-gray-600 mb-8">
      Type "ghbdtn" instead of "привет"? WTFKey detects and fixes it automatically.
    </p>

    <div class="rounded-lg overflow-hidden shadow-lg border border-gray-200">
      <%= image_tag "demo.gif",
          alt: "WTFKey demonstration",
          class: "w-full",
          loading: "lazy" %>
    </div>

    <p class="text-sm text-gray-500 mt-4">
      Works with any application. Just type and let WTFKey handle the rest.
    </p>
  </div>
</section>
```

## Demo GIF Requirements

Create/record a GIF showing:
1. User types "ghbdtn" in a text editor
2. WTFKey popup appears: "ghbdtn → привет"
3. User presses Enter
4. Text is replaced with "привет"

**Specs:**
- Resolution: 800x450 or similar 16:9
- Duration: 3-5 seconds
- File size: <2MB
- Save to: `app/assets/images/demo.gif`

## Tools for GIF

- macOS: Kap, Gifox
- Windows: ScreenToGif, ShareX
- Linux: Peek, Gifcurry

## Files to Create

- `app/views/pages/_demo.html.erb`
- `app/assets/images/demo.gif` (manually create)

## Dependencies

- RAILS-007 (Layout Template)

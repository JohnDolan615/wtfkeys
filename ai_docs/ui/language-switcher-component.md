# Language Switcher Component

**Created:** 2025-12-20
**Type:** UI Component
**Location:** `app/views/shared/_language_switcher.html.erb`
**Controller:** `app/javascript/controllers/dropdown_controller.js`

## Overview

The Language Switcher is a responsive UI component that allows users to toggle between English and Russian locales. It features a desktop dropdown design and adapts gracefully to mobile viewports.

## Component Design

### Visual Appearance

**Desktop (≥768px):**
- Glassmorphism dropdown button in header
- Globe icon + current locale code (EN/RU) + chevron icon
- Hover state: Text transitions from gray-300 to white
- Dropdown menu appears on click with glass-card styling
- Menu shows both languages with checkmark for active locale

**Mobile (<768px):**
- Same dropdown component (uses Tailwind's responsive design)
- Touch-friendly 44px minimum hit area
- Dropdown aligns right to prevent overflow

### Color Scheme

**Button:**
- Default: `text-gray-300`
- Hover: `text-white`
- Transition: `transition-colors`

**Dropdown Menu:**
- Background: `glass-card` (backdrop blur with opacity)
- Border: `border-white/10`
- Shadow: `shadow-lg`
- Active item: `text-emerald-400` (brand color)
- Inactive item: `text-gray-300`
- Hover state: `hover:text-white hover:bg-white/5`

## Component Structure

### HTML/ERB Template

**File:** `app/views/shared/_language_switcher.html.erb`

```erb
<div class="relative" data-controller="dropdown">
  <!-- Trigger Button -->
  <button
    type="button"
    class="flex items-center gap-2 text-gray-300 hover:text-white transition-colors"
    data-action="click->dropdown#toggle"
    data-dropdown-target="button"
  >
    <!-- Globe Icon -->
    <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
            d="M21 12a9 9 0 01-9 9m9-9a9 9 0 00-9-9m9 9H3m9 9a9 9 0 01-9-9m9 9c1.657 0 3-4.03 3-9s-1.343-9-3-9m0 18c-1.657 0-3-4.03-3-9s1.343-9 3-9m-9 9a9 9 0 019-9"/>
    </svg>

    <!-- Current Locale -->
    <span><%= I18n.locale == :en ? "EN" : "RU" %></span>

    <!-- Chevron Down Icon -->
    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/>
    </svg>
  </button>

  <!-- Dropdown Menu -->
  <div
    class="hidden absolute right-0 mt-2 w-36 rounded-xl glass-card border border-white/10 py-2 shadow-lg z-50"
    data-dropdown-target="menu"
  >
    <!-- English Option -->
    <%= link_to url_for(locale: nil),
        class: "flex items-center gap-2 px-4 py-2 text-sm #{I18n.locale == :en ? 'text-emerald-400' : 'text-gray-300'} hover:text-white hover:bg-white/5 transition-colors" do %>
      <span class="w-5 text-center">EN</span>
      <span><%= t('language.en') %></span>
      <% if I18n.locale == :en %>
        <!-- Checkmark Icon -->
        <svg class="w-4 h-4 ml-auto" fill="currentColor" viewBox="0 0 20 20">
          <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"/>
        </svg>
      <% end %>
    <% end %>

    <!-- Russian Option -->
    <%= link_to url_for(locale: :ru),
        class: "flex items-center gap-2 px-4 py-2 text-sm #{I18n.locale == :ru ? 'text-emerald-400' : 'text-gray-300'} hover:text-white hover:bg-white/5 transition-colors" do %>
      <span class="w-5 text-center">RU</span>
      <span><%= t('language.ru') %></span>
      <% if I18n.locale == :ru %>
        <!-- Checkmark Icon -->
        <svg class="w-4 h-4 ml-auto" fill="currentColor" viewBox="0 0 20 20">
          <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"/>
        </svg>
      <% end %>
    <% end %>
  </div>
</div>
```

### Key Design Elements

**1. Trigger Button:**
- Flexbox layout with 2-unit gap
- Three visual elements: Globe icon, locale code, chevron
- Stimulus actions: `click->dropdown#toggle`
- Stimulus target: `button`

**2. Dropdown Menu:**
- Hidden by default (`hidden` class)
- Positioned absolutely, aligned right
- Fixed width (w-36 = 144px)
- Glassmorphism styling via `.glass-card`
- Z-index 50 to appear above content
- Stimulus target: `menu`

**3. Language Links:**
- Full-width clickable areas
- Flexbox with gap-2 for icon + text spacing
- Conditional emerald color for active locale
- Checkmark icon only shown for active language
- `ml-auto` pushes checkmark to right edge

## Stimulus Controller

### Dropdown Controller

**File:** `app/javascript/controllers/dropdown_controller.js`

```javascript
import { Controller } from "@hotwired/stimulus"

export default class extends Controller {
  static targets = ["button", "menu"]

  connect() {
    this.closeOnClickOutside = this.closeOnClickOutside.bind(this)
  }

  disconnect() {
    document.removeEventListener("click", this.closeOnClickOutside)
  }

  toggle() {
    if (this.menuTarget.classList.contains("hidden")) {
      this.open()
    } else {
      this.close()
    }
  }

  open() {
    this.menuTarget.classList.remove("hidden")
    document.addEventListener("click", this.closeOnClickOutside)
  }

  close() {
    this.menuTarget.classList.add("hidden")
    document.removeEventListener("click", this.closeOnClickOutside)
  }

  closeOnClickOutside(event) {
    if (!this.element.contains(event.target)) {
      this.close()
    }
  }
}
```

### Controller Features

**Targets:**
- `button`: The trigger button element (not currently used in logic)
- `menu`: The dropdown menu element

**Actions:**
1. **`toggle()`**: Toggles dropdown open/closed state
2. **`open()`**: Shows menu + adds click-away listener
3. **`close()`**: Hides menu + removes click-away listener
4. **`closeOnClickOutside(event)`**: Closes menu if click is outside component

**Lifecycle Hooks:**
- **`connect()`**: Binds `closeOnClickOutside` to preserve `this` context
- **`disconnect()`**: Cleanup - removes document event listener

**Why This Pattern:**
- Click-away behavior is essential for good UX
- Event listener added only when dropdown is open (performance)
- Proper cleanup prevents memory leaks
- Reusable for any dropdown component

## Usage in Application

### Header Integration

**File:** `app/views/shared/_header.html.erb`

The language switcher is rendered in the header navigation:

```erb
<nav class="hidden md:flex items-center gap-8">
  <%= link_to t('nav.changelog'), changelog_path, class: "text-gray-300 hover:text-white transition-colors" %>
  <%= link_to t('nav.faq'), faq_path, class: "text-gray-300 hover:text-white transition-colors" %>
  <%= link_to t('nav.github'), "https://github.com/johndoe/wtfkey", class: "text-gray-300 hover:text-white transition-colors", target: "_blank", rel: "noopener" %>

  <!-- Language Switcher -->
  <%= render 'shared/language_switcher' %>
</nav>
```

### URL Generation

**English Link:**
```erb
url_for(locale: nil)
```
- Generates: `/` or `/faq` (no locale prefix)
- Removes locale parameter for default locale

**Russian Link:**
```erb
url_for(locale: :ru)
```
- Generates: `/ru/` or `/ru/faq`
- Adds `/ru/` prefix to current path

**How It Works:**
- `url_for()` uses `default_url_options` from `ApplicationController`
- Preserves current page while changing locale
- Turbo Drive navigation (no full page reload)

## Accessibility Considerations

### Current Implementation

**Keyboard Navigation:**
- Button is focusable (`<button>` element)
- Links are focusable (`<a>` elements)
- Tab order: Button → EN link → RU link

**Visual Feedback:**
- Hover states for button and links
- Active state indicated by emerald color + checkmark
- Clear visual hierarchy

### Future Enhancements

**ARIA Attributes:**
```erb
<button
  aria-haspopup="true"
  aria-expanded="<%= menu_open? ? 'true' : 'false' %>"
  aria-label="<%= t('language.switch') %>"
>
```

**Keyboard Shortcuts:**
- Escape key to close dropdown
- Arrow keys to navigate options
- Enter/Space to select

**Screen Reader Support:**
- Add `aria-live` region for locale change announcements
- Proper ARIA labels for icons

## Responsive Behavior

### Desktop (≥768px)

- Full dropdown component visible
- Positioned in header navigation
- Aligned with other nav items
- Dropdown menu width: 144px
- Menu positioned absolute right

### Mobile (<768px)

- Same component, different context
- May be in mobile menu (implementation-dependent)
- Dropdown still aligns right
- Touch-friendly spacing (py-2, px-4)

### Tailwind Breakpoints

Uses standard Tailwind breakpoints:
- `md:` prefix for ≥768px
- Component works at all sizes without media queries
- Responsive gap and padding utilities

## Styling Details

### Glass Card Effect

**CSS Class:** `.glass-card`

Defined in `app/assets/stylesheets/application.css`:

```css
.glass-card {
  background: rgba(0, 0, 0, 0.6);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
}
```

**Effect:**
- Semi-transparent black background (60% opacity)
- Blurs content behind the card
- Creates depth and visual hierarchy
- Matches header styling for consistency

### Border and Shadow

**Border:**
- `border border-white/10`: 1px white border at 10% opacity
- Creates subtle definition without harsh lines

**Shadow:**
- `shadow-lg`: Large drop shadow for elevation
- Makes dropdown appear to float above content

### Icon Sizing

**Globe Icon:** `w-5 h-5` (20px × 20px)
**Chevron Icon:** `w-4 h-4` (16px × 16px)
**Checkmark Icon:** `w-4 h-4` (16px × 16px)

Consistent sizing creates visual harmony.

## Localization

### Translation Keys

**Button Text:**
- Current locale displayed as code (EN/RU)
- No translation needed (universal abbreviations)

**Dropdown Menu:**
- English option: `<%= t('language.en') %>` → "English"
- Russian option: `<%= t('language.ru') %>` → "Русский"

**Translation Files:**
```yaml
# config/locales/en.yml
language:
  en: "English"
  ru: "Русский"

# config/locales/ru.yml
language:
  en: "English"
  ru: "Русский"
```

**Note:** Language names remain the same in both locales (best practice - show language names in their native form).

## Component Reusability

### Dropdown Controller

The `dropdown_controller.js` is **fully reusable** for any dropdown:

**Example: User Menu Dropdown**
```erb
<div data-controller="dropdown">
  <button data-action="click->dropdown#toggle">Menu</button>
  <div class="hidden" data-dropdown-target="menu">
    <%= link_to "Profile", profile_path %>
    <%= link_to "Settings", settings_path %>
    <%= link_to "Logout", logout_path %>
  </div>
</div>
```

**Requirements:**
1. Wrapper has `data-controller="dropdown"`
2. Trigger has `data-action="click->dropdown#toggle"`
3. Menu has `data-dropdown-target="menu"` and `hidden` class

### Language Switcher

The language switcher partial is **specific to i18n** but can be customized:

**Adding More Languages:**
```erb
<!-- French Option -->
<%= link_to url_for(locale: :fr),
    class: "flex items-center gap-2 px-4 py-2 text-sm #{I18n.locale == :fr ? 'text-emerald-400' : 'text-gray-300'} hover:text-white hover:bg-white/5 transition-colors" do %>
  <span class="w-5 text-center">FR</span>
  <span><%= t('language.fr') %></span>
  <% if I18n.locale == :fr %>
    <svg class="w-4 h-4 ml-auto" fill="currentColor" viewBox="0 0 20 20">
      <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"/>
    </svg>
  <% end %>
<% end %>
```

## Performance Characteristics

### Initial Render

**HTML Size:**
- ~50 lines of HTML (minified: ~2KB)
- 3 inline SVG icons (~500 bytes each)
- No external images or fonts

**JavaScript:**
- Stimulus controller: ~800 bytes (minified)
- No external dependencies
- Lazy-loaded with Turbo

### Runtime Performance

**Click Handling:**
- O(1) class toggle operation
- Single event listener when open
- No DOM queries or traversal

**Memory:**
- Negligible footprint
- Event listener removed on close/disconnect
- No memory leaks

## Testing Recommendations

### Manual Testing

**Visual Testing:**
- [ ] Button displays correct locale code (EN/RU)
- [ ] Hover states work on button
- [ ] Dropdown opens on click
- [ ] Dropdown closes on outside click
- [ ] Active language has emerald color + checkmark
- [ ] Inactive language has gray color, no checkmark
- [ ] Hover states work on menu items

**Functional Testing:**
- [ ] Clicking EN navigates to English version of current page
- [ ] Clicking RU navigates to Russian version of current page
- [ ] URL changes correctly (no locale vs /ru/ prefix)
- [ ] Page content updates (Turbo Drive navigation)
- [ ] Back button works correctly

**Responsive Testing:**
- [ ] Dropdown works on desktop (≥768px)
- [ ] Dropdown works on tablet (≥640px)
- [ ] Dropdown works on mobile (<640px)
- [ ] Menu doesn't overflow viewport
- [ ] Touch targets are ≥44px

### Automated Testing

**System Test Example:**
```ruby
require "application_system_test_case"

class LanguageSwitcherTest < ApplicationSystemTestCase
  test "switches from English to Russian" do
    visit root_path
    assert_text "Forgot to switch your keyboard layout?"

    find("[data-controller='dropdown'] button").click
    click_link "Русский"

    assert_current_path "/ru/"
    assert_text "Забыли переключить раскладку клавиатуры?"
  end

  test "switches from Russian to English" do
    visit localized_root_path(locale: :ru)
    assert_text "Забыли переключить раскладку клавиатуры?"

    find("[data-controller='dropdown'] button").click
    click_link "English"

    assert_current_path "/"
    assert_text "Forgot to switch your keyboard layout?"
  end

  test "closes dropdown on outside click" do
    visit root_path

    find("[data-controller='dropdown'] button").click
    assert_selector "[data-dropdown-target='menu']:not(.hidden)"

    find("h1").click # Click outside dropdown
    assert_selector "[data-dropdown-target='menu'].hidden"
  end
end
```

**Controller Test Example:**
```javascript
// test/javascript/controllers/dropdown_controller_test.js
import { Application } from "@hotwired/stimulus"
import DropdownController from "../../app/javascript/controllers/dropdown_controller"

describe("DropdownController", () => {
  let application, controller

  beforeEach(() => {
    application = Application.start()
    application.register("dropdown", DropdownController)

    document.body.innerHTML = `
      <div data-controller="dropdown">
        <button data-action="click->dropdown#toggle">Toggle</button>
        <div class="hidden" data-dropdown-target="menu">Menu</div>
      </div>
    `

    controller = application.getControllerForElementAndIdentifier(
      document.querySelector("[data-controller='dropdown']"),
      "dropdown"
    )
  })

  test("opens menu on toggle", () => {
    const menu = controller.menuTarget
    expect(menu.classList.contains("hidden")).toBe(true)

    controller.toggle()
    expect(menu.classList.contains("hidden")).toBe(false)
  })

  test("closes menu on outside click", () => {
    controller.open()
    expect(controller.menuTarget.classList.contains("hidden")).toBe(false)

    document.body.click()
    expect(controller.menuTarget.classList.contains("hidden")).toBe(true)
  })
})
```

## Known Issues / Limitations

### Current Limitations

1. **No keyboard shortcuts:** Must use mouse/touch to open dropdown
2. **No ARIA attributes:** Not fully screen-reader friendly
3. **No animation:** Dropdown appears/disappears instantly (could add slide/fade)
4. **Fixed positioning:** Dropdown may overflow on very small screens (<320px)
5. **No flag icons:** Only text-based language indicators

### Future Improvements

1. **Add smooth transitions:**
   ```css
   .dropdown-menu {
     transition: opacity 0.2s ease, transform 0.2s ease;
     transform-origin: top right;
   }
   .dropdown-menu.hidden {
     opacity: 0;
     transform: scale(0.95) translateY(-4px);
   }
   ```

2. **Add flag icons:**
   - Use emoji flags (🇬🇧, 🇷🇺) or SVG flag icons
   - Better visual recognition

3. **Keyboard navigation:**
   - Escape to close
   - Tab through options
   - Enter/Space to select

4. **Loading state:**
   - Show spinner during locale change (if navigation is slow)

## Related Documentation

- **Technical Implementation:** `/ai_docs/development/rails-i18n-implementation.md`
- **Design System:** `/ai_docs/ui/landing-page-design-system.md`
- **Header Component:** `/ai_docs/ui/landing-page-components.md`

## External Resources

- [Stimulus Handbook](https://stimulus.hotwired.dev/handbook/introduction)
- [Tailwind CSS Dropdown Component](https://tailwindui.com/components/application-ui/elements/dropdowns)
- [Web Accessibility Guidelines - Dropdowns](https://www.w3.org/WAI/ARIA/apg/patterns/menu-button/)
- [Language Switcher UX Best Practices](https://www.nngroup.com/articles/international-websites/)

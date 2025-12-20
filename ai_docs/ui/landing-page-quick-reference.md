# Landing Page Quick Reference

**Last Updated:** 2025-12-20

## Quick Links to Documentation

- [Design System](/Users/johnndolan/Documents/projects/WTFKey/ai_docs/ui/landing-page-design-system.md) - Colors, typography, CSS classes
- [Components](/Users/johnndolan/Documents/projects/WTFKey/ai_docs/ui/landing-page-components.md) - Component architecture and usage
- [Redesign December 2025](/Users/johnndolan/Documents/projects/WTFKey/ai_docs/ui/landing-page-redesign-december-2025.md) - Bento grid & Supabase-inspired cards
- [Implementation](/Users/johnndolan/Documents/projects/WTFKey/ai_docs/development/rails-landing-page-implementation.md) - Technical details and setup
- [CHANGELOG](/Users/johnndolan/Documents/projects/WTFKey/ai_docs/development/CHANGELOG.md) - Complete development history

## File Structure at a Glance

```
app/
├── views/
│   ├── layouts/
│   │   └── application.html.erb          # Main layout + SEO
│   ├── shared/
│   │   ├── _header.html.erb              # Fixed header (no theme toggle)
│   │   └── _footer.html.erb              # Footer with links
│   └── pages/
│       ├── _hero.html.erb                # Hero section with gradient
│       ├── _download_buttons.html.erb    # OS-aware download CTAs
│       ├── _demo.html.erb                # How It Works with showcase cards
│       ├── _features.html.erb            # Bento grid layout
│       ├── features/
│       │   ├── _cross_platform_card.html.erb    # Large 2x2 card
│       │   ├── _zero_telemetry_card.html.erb    # Tall 1x2 card
│       │   ├── _instant_detection_card.html.erb # Wide 2x1 with typing demo
│       │   ├── _minimal_footprint_card.html.erb # Small 1x1 card
│       │   ├── _configurable_card.html.erb      # Wide 2x1 card
│       │   └── _open_source_card.html.erb       # Banner 3x1 card
│       ├── _faq_preview.html.erb         # 6 FAQs for homepage
│       ├── _faq_item.html.erb            # FAQ accordion item
│       ├── _recent_releases.html.erb     # 3 latest releases
│       └── faq.html.erb                  # Full FAQ page (17 Q&A)
├── javascript/
│   └── controllers/
│       ├── platform_detector_controller.js  # OS detection
│       ├── typing_demo_controller.js        # Typing animation (NEW)
│       └── accordion_controller.js          # FAQ accordion
└── assets/
    └── tailwind/
        └── application.css               # Custom CSS + animations
```

## Custom CSS Classes

| Class | Purpose | Example |
|-------|---------|---------|
| `.hero-gradient` | Shader-style gradient background | Hero sections |
| `.gradient-text` | Purple → Blue → Cyan text | Headings, CTAs |
| `.glass-card` | Glassmorphism effect | Cards, header, footer |
| `.glow-hover` | Purple glow on hover | Interactive cards, buttons |
| `.bento-grid` | Asymmetric grid layout | Features section |
| `.bento-card-large` | 2x2 grid card | Cross-platform card |
| `.bento-card-tall` | 1x2 grid card | Zero telemetry card |
| `.bento-card-wide` | 2x1 grid card | Instant detection, Configurable |
| `.bento-card-banner` | 3x1 grid card | Open source card |
| `.showcase-card` | Supabase-style card | Demo section cards |

## Color Palette Cheat Sheet

```css
/* Backgrounds */
--black: #000000;
--dark-gray: #0d0d0d;
--darker-gray: #1a1a1a;

/* Gradients */
--purple: #7c3aed;   /* violet-600 */
--blue: #3b82f6;     /* blue-500 */
--cyan: #06b6d4;     /* cyan-500 */

/* Text */
--white: #ffffff;
--gray-300: #d1d5db;
--gray-400: #9ca3af;
--gray-500: #6b7280;
```

## Component Usage Examples

### Rendering Bento Grid Feature Cards
```erb
<!-- In _features.html.erb -->
<div class="bento-grid max-w-6xl mx-auto">
  <%= render "pages/features/cross_platform_card" %>
  <%= render "pages/features/zero_telemetry_card" %>
  <%= render "pages/features/instant_detection_card" %>
  <%= render "pages/features/minimal_footprint_card" %>
  <%= render "pages/features/configurable_card" %>
  <%= render "pages/features/open_source_card" %>
</div>
```

### Rendering an FAQ Item
```erb
<%= render "faq_item",
    question: "How do I get started?",
    answer: "Simply download the app and follow the setup wizard." %>
```

### Using Typing Demo Controller
```erb
<div data-controller="typing-demo"
     data-typing-demo-wrong-value="ghbdtn"
     data-typing-demo-correct-value="привет">
  <span data-typing-demo-target="wrongText"></span>
  <span data-typing-demo-target="correctText"></span>
</div>
```

## Required Variables for Homepage

```ruby
# app/controllers/pages_controller.rb
class PagesController < ApplicationController
  def index
    @download_count = Download.total_count
    @latest_releases = Release.order(released_at: :desc).limit(3)
  end
end
```

## Required Routes

```ruby
# config/routes.rb
root "pages#index"
get "faq", to: "pages#faq"
post "downloads/:platform", to: "downloads#create", as: :download
```

## Responsive Grid Breakpoints

| Screen Size | Columns | Breakpoint |
|-------------|---------|------------|
| Mobile | 1 | < 768px |
| Tablet | 2 | 768px - 1024px |
| Desktop | 3 | > 1024px |

## Stimulus Controllers

### Platform Detector
- **Purpose:** Auto-detect user's OS
- **Targets:** `mainForm`, `mainText`, `mainIcon`, platform links
- **Actions:** Automatic on connect

### Typing Demo (NEW 2025-12-20)
- **Purpose:** Animate typing demonstration
- **Targets:** `wrongText`, `correctText`, `result`
- **Values:** `wrong`, `correct`, `typingSpeed`, `pauseDuration`
- **Actions:** Automatic loop on connect

### Accordion
- **Purpose:** FAQ expand/collapse
- **Targets:** `content`, `icon`
- **Actions:** `click->accordion#toggle`
- **Behavior:** Only one open at a time

## Common Tailwind Patterns

### Section Wrapper
```html
<section class="py-24 bg-gradient-to-b from-black to-gray-950">
  <div class="container mx-auto px-6">
    <!-- Content -->
  </div>
</section>
```

### Section Header
```html
<div class="text-center mb-16">
  <h2 class="text-4xl md:text-5xl font-bold mb-4">
    <span class="gradient-text">Section Title</span>
  </h2>
  <p class="text-xl text-gray-400 max-w-2xl mx-auto">
    Section description
  </p>
</div>
```

### Glass Card
```html
<div class="glass-card rounded-2xl p-8 glow-hover">
  <!-- Content -->
</div>
```

### Gradient Button
```html
<button class="btn-gradient glow-hover text-white font-bold px-12 py-5 rounded-xl">
  Download Now
</button>
```

## Known Issues & TODOs

### Missing CSS
- [ ] `.scroll-indicator` animation
- [ ] `.accordion-content` expand/collapse animation
- [ ] `.btn-gradient` class definition

### Missing JavaScript
- [ ] Mobile menu Stimulus controller

### Missing Functionality
- [ ] Download file serving
- [ ] Changelog page
- [ ] Demo video/GIF
- [ ] Analytics integration

## Testing Checklist

### Visual
- [ ] Chrome, Firefox, Safari, Edge
- [ ] Mobile (iOS Safari, Android Chrome)
- [ ] All breakpoints (mobile, tablet, desktop)
- [ ] Glassmorphism works (backdrop-filter support)

### Functional
- [ ] Platform detection works
- [ ] Download buttons POST correctly
- [ ] FAQ accordion expands/collapses
- [ ] Flash messages display
- [ ] All links work

### Accessibility
- [ ] Keyboard navigation
- [ ] Screen reader compatibility
- [ ] Color contrast (WCAG AA/AAA)
- [ ] Focus indicators visible

## Quick Commands

### Development
```bash
# Start Rails server
bin/dev

# Watch Tailwind CSS changes
bin/rails tailwindcss:watch

# Rails console
bin/rails console
```

### Database
```bash
# Run migrations
bin/rails db:migrate

# Seed data
bin/rails db:seed

# Reset database
bin/rails db:reset
```

### Testing
```bash
# Run tests
bin/rails test

# Run system tests
bin/rails test:system

# Linting
bin/rubocop
```

## Page Structure Summary

### Homepage (`pages#index`)
1. Hero Section - Full viewport with gradient, tagline, download counter
2. Download Buttons - OS-aware CTAs
3. How It Works - Demo + 3 Supabase-inspired showcase cards
4. Features Section - 6 bento grid cards with unique visuals
5. FAQ Preview - 6 common questions
6. Recent Releases - 3 latest releases (if available)

### FAQ Page (`pages#faq`)
1. Page Header - Title and description
2. Installation - 3 questions
3. Usage - 3 questions
4. Configuration - 3 questions
5. Security & Privacy - 4 questions
6. Additional Help - 4 questions
7. Bottom CTA - Back to Home + GitHub Discussions

## Design Principles

1. **Dark-only:** Pure black backgrounds (light theme removed 2025-12-20)
2. **JetBrains-inspired:** Modern developer tool aesthetic
3. **Glassmorphism:** Translucent cards with backdrop blur
4. **Gradient accents:** Purple → Blue → Cyan for visual hierarchy
5. **Asymmetric layouts:** Bento grids for visual interest
6. **Visual demonstrations:** Cards show features, not just describe
7. **Mobile-first:** Responsive design from mobile up
8. **Performance:** Minimal JavaScript, CSS-based effects
9. **Accessibility:** WCAG AA/AAA compliant contrast ratios

## Support & Resources

- [Tailwind CSS Docs](https://tailwindcss.com/docs)
- [Stimulus Handbook](https://stimulus.hotwired.dev/handbook/introduction)
- [Rails Guides](https://guides.rubyonrails.org/)
- [Project README](/Users/johnndolan/Documents/projects/WTFKey/README.md)
- [CLAUDE.md](/Users/johnndolan/Documents/projects/WTFKey/CLAUDE.md)

## Contact & Contributions

- GitHub: [johndolan615/wtfkey](https://github.com/johndolan615/wtfkey)
- Issues: Report bugs via GitHub Issues
- Contributions: PRs welcome!

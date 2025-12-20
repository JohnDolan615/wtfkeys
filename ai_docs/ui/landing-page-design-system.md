# WTFKey Landing Page Design System

**Created:** 2025-12-19
**Status:** Implemented
**Related Tasks:** RAILS-007 through RAILS-014

## Overview

The WTFKey landing page implements a modern dark theme design system inspired by JetBrains products, featuring shader-style gradient backgrounds, glassmorphism effects, and a purple-blue-cyan color palette.

## Design Philosophy

- **Dark-only:** Pure black backgrounds (#000) with layered gradients (light theme removed 2025-12-20)
- **JetBrains-inspired:** Modern developer tool aesthetic
- **Glassmorphism:** Translucent cards with backdrop blur effects
- **Gradient accents:** Purple to blue to cyan gradients for visual hierarchy
- **Minimal and focused:** Clean typography with clear visual hierarchy
- **Asymmetric layouts:** Bento-grid designs for visual interest (added 2025-12-20)

## Color Palette

### Primary Colors

- **Black Backgrounds:**
  - Pure Black: `#000000` (rgb(0, 0, 0))
  - Dark Gray: `#0d0d0d` (rgb(13, 13, 13))
  - Darker Gray: `#1a1a1a` (rgb(26, 26, 26))

- **Gradient Colors:**
  - Purple: `#7c3aed` (Tailwind violet-600)
  - Blue: `#3b82f6` (Tailwind blue-500)
  - Cyan: `#06b6d4` (Tailwind cyan-500)

- **Text Colors:**
  - Primary: `#ffffff` (white)
  - Secondary: `#d1d5db` (gray-300)
  - Tertiary: `#9ca3af` (gray-400)
  - Muted: `#6b7280` (gray-500)

### Usage Guidelines

- Use pure black (#000) for main backgrounds
- Use gradient colors for accents, highlights, and interactive elements
- White text for headings, gray-300 for body text
- Gray-400/500 for less important text and captions

## Typography

### Font Stack

```css
font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
```

### Scale

- **Hero Title:** 7xl to 9xl (responsive), bold
- **Section Headers:** 4xl to 5xl, bold
- **Subheadings:** 2xl to 3xl, medium
- **Body:** lg to xl, regular
- **Small Text:** sm to base, regular

### Usage

- Hero titles use gradient text effect
- Section headers use gradient text sparingly for emphasis
- Body text uses gray-300 to gray-400 for readability on dark backgrounds

## Custom CSS Classes

All custom classes are defined in `/Users/johnndolan/Documents/projects/WTFKey/app/assets/tailwind/application.css`

### 1. `.hero-gradient`

Shader/mesh gradient background for hero sections.

```css
.hero-gradient {
  background:
    radial-gradient(ellipse at 20% 0%, rgba(124, 58, 237, 0.3) 0%, transparent 50%),
    radial-gradient(ellipse at 80% 0%, rgba(6, 182, 212, 0.3) 0%, transparent 50%),
    radial-gradient(ellipse at 50% 100%, rgba(59, 130, 246, 0.2) 0%, transparent 50%),
    #000;
}
```

**Usage:** Apply to full-viewport hero sections for an animated gradient effect.

### 2. `.gradient-text`

Gradient text fill effect (purple to blue to cyan).

```css
.gradient-text {
  background: linear-gradient(135deg, #7c3aed 0%, #3b82f6 50%, #06b6d4 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}
```

**Usage:** Apply to headings, brand names, and important CTAs.

### 3. `.glass-card`

Glassmorphism card effect with backdrop blur.

```css
.glass-card {
  background: rgba(255, 255, 255, 0.05);
  backdrop-filter: blur(10px);
  border: 1px solid rgba(255, 255, 255, 0.1);
}
```

**Usage:** Apply to cards, modals, header, and containers that should have a frosted glass appearance.

### 4. `.glow-hover`

Purple glow effect on hover.

```css
.glow-hover {
  transition: box-shadow 0.3s ease;
}
.glow-hover:hover {
  box-shadow: 0 0 30px rgba(124, 58, 237, 0.3);
}
```

**Usage:** Apply to interactive cards and buttons for emphasis on hover.

### 5. `.btn-gradient`

Not explicitly defined but referenced in templates. Implemented inline via Tailwind utilities with gradient backgrounds.

**Pattern:**
```html
<button class="btn-gradient glow-hover text-white font-bold px-12 py-5 rounded-xl">
  <!-- Uses inline gradient via Tailwind -->
</button>
```

### 6. `.scroll-indicator`

Animated scroll indicator (referenced but animation not defined in CSS).

**Usage:** Placed at bottom of hero section to indicate scrollable content below.

## Layout Structure

### Grid System

Uses Tailwind's responsive grid:
- Mobile: 1 column
- Tablet (md): 2 columns
- Desktop (lg): 3 columns

### Spacing

- Section padding: `py-24` (96px vertical)
- Container max-width: `max-w-6xl` for content, `max-w-4xl` for focused content
- Card spacing: `p-8` internal padding
- Gap between cards: `gap-8`

### Responsive Breakpoints

Following Tailwind defaults:
- sm: 640px
- md: 768px
- lg: 1024px
- xl: 1280px

## Component Patterns

### Card Pattern

```html
<div class="glass-card rounded-2xl p-8 glow-hover">
  <!-- Content -->
</div>
```

### Button Pattern

```html
<button class="btn-gradient glow-hover text-white font-bold text-lg px-12 py-5 rounded-xl shadow-2xl">
  <!-- Icon + Text -->
</button>
```

### Section Pattern

```html
<section class="py-24 bg-[gradient-variant]">
  <div class="container mx-auto px-6">
    <div class="text-center mb-16">
      <h2 class="text-4xl md:text-5xl font-bold mb-4">
        <span class="gradient-text">Section Title</span>
      </h2>
      <p class="text-xl text-gray-400 max-w-2xl mx-auto">
        Section description
      </p>
    </div>
    <!-- Section content -->
  </div>
</section>
```

## Accessibility

### Color Contrast

- White text on black backgrounds: 21:1 ratio (WCAG AAA)
- Gray-300 text on black: 15.3:1 ratio (WCAG AAA)
- Gray-400 text on black: 11.5:1 ratio (WCAG AAA)

### Interactive Elements

- All buttons have visible focus states
- Links have hover effects with color transitions
- Form elements have clear focus indicators
- Icons have aria-hidden attributes where appropriate

### Semantic HTML

- Proper heading hierarchy (h1 → h2 → h3)
- Semantic HTML5 elements (header, nav, main, section, footer)
- ARIA labels where needed
- Alt text for images (when implemented)

## Animation & Transitions

### Hover Transitions

```css
transition: colors 0.3s ease;      /* Text color changes */
transition: opacity 0.3s ease;     /* Opacity fades */
transition: transform 0.3s ease;   /* Scale/position changes */
transition: box-shadow 0.3s ease;  /* Glow effects */
```

### Interactive States

- Links: opacity-80 on hover
- Buttons: glow effect on hover
- Cards: glow effect on hover + slight scale on icon/title
- Icons: rotate/scale on interaction

## Browser Support

- Modern browsers (Chrome, Firefox, Safari, Edge)
- Backdrop-filter support required for glassmorphism
- CSS Grid and Flexbox support required
- Fallback: Solid backgrounds without blur effects

## Performance Considerations

- Backdrop-filter can be GPU-intensive (used sparingly)
- Gradient backgrounds are CSS-based (no images)
- SVG icons inline (no HTTP requests)
- Responsive images using srcset (when images added)

## Recent Updates

**2025-12-20:**
- Removed light theme support (dark theme is now the only option)
- Added bento-grid layout system for asymmetric card layouts
- Added 10+ new CSS animations for feature cards
- Added Supabase-inspired showcase card design pattern
- Added typing demo Stimulus controller

See: [Landing Page Redesign - December 2025](/Users/johnndolan/Documents/projects/WTFKey/ai_docs/ui/landing-page-redesign-december-2025.md)

## Future Enhancements

- Implement scroll animations for sections
- Add proper animation for scroll indicator
- Consider reducing backdrop-filter usage for better mobile performance
- Add prefers-reduced-motion media queries for accessibility
- Add intersection observer for on-scroll animation triggers

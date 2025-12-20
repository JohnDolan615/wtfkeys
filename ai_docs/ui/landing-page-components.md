# WTFKey Landing Page Components

**Created:** 2025-12-19
**Status:** Implemented
**Related Tasks:** RAILS-007 through RAILS-014

## Component Architecture

The landing page is built using Rails partials with a component-based architecture. Each section is isolated in its own partial for maintainability and reusability.

## Layout Components

### Application Layout

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/views/layouts/application.html.erb`

**Purpose:** Main application wrapper with meta tags, header, footer, and flash messages.

**Key Features:**
- Comprehensive SEO meta tags (title, description, keywords)
- Open Graph meta tags for social sharing
- Twitter Card meta tags
- PWA-ready (manifest commented out)
- Dark theme (bg-black, text-white)
- Fixed header with proper spacing (mt-24 on main)
- Flash message support with custom styling

**SEO Configuration:**
```erb
<title><%= content_for(:title) || "WTFKey - Master Your Keyboard Shortcuts" %></title>
<meta name="description" content="...">
<meta property="og:title" content="...">
<meta name="twitter:card" content="summary_large_image">
```

### Header Component

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/views/shared/_header.html.erb`

**Purpose:** Fixed glassmorphism header with navigation.

**Key Features:**
- Fixed positioning (z-50)
- Glassmorphism effect (glass-card class)
- Gradient logo text
- Responsive navigation (desktop + mobile menu)
- GitHub icon with SVG
- Mobile menu controller integration (Stimulus)

**Navigation Items:**
- Logo (links to root)
- Changelog (placeholder link)
- FAQ (links to FAQ page)
- GitHub (external link with icon)

**Mobile Behavior:**
- Hamburger menu button (md:hidden)
- Collapsible menu with Stimulus controller
- Same navigation items as desktop

### Footer Component

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/views/shared/_footer.html.erb`

**Purpose:** Site footer with links and copyright.

**Key Features:**
- Border-top with white/10 opacity
- Backdrop blur effect
- Links to GitHub and license
- Copyright with dynamic year
- Rails/Ruby version display

**Layout:**
- Left: GitHub link + License link
- Right: Copyright notice
- Bottom: Tech stack info (Rails + Ruby versions)

## Page Sections

### 1. Hero Section

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/views/pages/_hero.html.erb`

**Purpose:** Full-viewport hero with branding and main CTA.

**Key Features:**
- Full-screen height (min-h-screen)
- Shader gradient background (.hero-gradient)
- Decorative background elements (colored blur circles)
- Massive gradient title (7xl to 9xl responsive)
- Russian tagline + English subtitle
- Download buttons component
- Download counter display
- Scroll indicator at bottom

**Content Structure:**
```
WTFKey (gradient text, huge)
↓
Забыл переключить раскладку? Не проблема. (Russian tagline)
↓
Cross-platform keyboard layout auto-switcher (English)
↓
[Download Buttons Component]
↓
Downloaded by X developers worldwide
↓
[Scroll Indicator]
```

**Variables Required:**
- `@download_count` - total download counter

### 2. Download Buttons Component

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/views/pages/_download_buttons.html.erb`

**Purpose:** Smart platform-aware download buttons with OS detection.

**Key Features:**
- Stimulus controller integration (platform-detector)
- Main CTA button (dynamically updates based on OS)
- Platform-specific download forms (Windows, macOS, Linux)
- POST method for download tracking
- GitHub source link
- SVG icons for each platform

**Stimulus Targets:**
- `mainForm` - Main download form
- `mainText` - Button text (e.g., "Download for macOS")
- `mainIcon` - Platform icon
- `windowsLink` / `macosLink` / `linuxLink` - Individual platform links

**JavaScript Controller:**
- Detects user's OS via navigator.userAgent
- Updates main button text and icon
- Highlights current platform link
- Defaults to Windows if detection fails

**Routes Used:**
- `POST /downloads/windows`
- `POST /downloads/macos`
- `POST /downloads/linux`

### 3. Demo Section (How It Works)

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/views/pages/_demo.html.erb`

**Purpose:** Visual demonstration of WTFKey's functionality with Supabase-inspired showcase cards.

**Updated:** 2025-12-20 - Added Supabase-inspired showcase cards

**Key Features:**
- "How It Works" heading with gradient text
- Main demo area with before/after example
- Three Supabase-inspired showcase cards with interactive hover effects

**Main Demo Area:**
- Large glassmorphic card
- Bouncing keyboard emoji animation
- Before/After text comparison:
  - Before: "ghbdtn" (red text in code block)
  - After: "привет" (gradient text in code block)
- Down arrow indicator
- Descriptive caption with inline code snippets
- Animated background orbs (pulsing glow effect)

**Showcase Cards (Supabase-inspired):**

Three cards featuring icon showcase areas with interactive hover effects:

#### 1. Instant Detection Card
- **Accent Color:** Emerald green
- **Icons:** Lightning, Clock, Checkmark
- **Hover Effect:** Icons change to emerald/cyan/blue with staggered delays
- **Content:** "Recognizes layout mistakes in under 10ms..."
- **Learn more link** with animated arrow

#### 2. Smart Correction Card
- **Accent Color:** Cyan
- **Icons:** Cursor, Sliders, Settings gear
- **Hover Effect:** Icons transition through emerald/cyan/blue
- **Content:** "Choose between popup notifications, hotkey triggers..."
- **Learn more link** with animated arrow

#### 3. Multi-Language Card
- **Accent Color:** Blue
- **Icons:** "EN" badge, "RU" badge, Plus icon
- **Hover Effect:** Language badges get colored borders/backgrounds
- **Content:** "Supports English, Russian, Ukrainian, and more..."
- **Learn more link** with animated arrow

**Design Pattern:**
```html
<div class="group showcase-card hover:border-[color]/30">
  <!-- Icon Showcase Area (h-32) -->
  <div class="h-32 bg-gradient-to-br from-gray-900/80 to-black">
    <!-- Background glow on hover -->
    <div class="group-hover:opacity-100 transition-opacity"></div>
    <!-- 3 icon boxes with staggered animations -->
  </div>

  <!-- Content (p-6) -->
  <div class="p-6">
    <h3>Title</h3>
    <p>Description</p>
    <a>Learn more →</a>
  </div>
</div>
```

**Interactive Effects:**
- Card lifts 4px on hover
- Border color transitions to accent color
- Background glow fades in from transparent
- Individual icons animate with 0ms/75ms/100ms delays
- Arrow in link translates right on hover

**See Also:** [Landing Page Redesign - December 2025](/Users/johnndolan/Documents/projects/WTFKey/ai_docs/ui/landing-page-redesign-december-2025.md) for detailed showcase card documentation.

**Learn More Navigation Links:**

Added: 2025-12-20

Each of the three showcase cards now includes a "Learn more →" link that navigates to specific sections of the FAQ page using anchor navigation:

1. **Instant Detection Card** → Links to FAQ Usage section
   - English: `/faq#faq-usage`
   - Russian: `/ru/faq#faq-usage`
   - Target: FAQ section explaining how detection and correction works

2. **Smart Correction Card** → Links to FAQ Usage section
   - English: `/faq#faq-usage`
   - Russian: `/ru/faq#faq-usage`
   - Target: FAQ section explaining correction modes and switching

3. **Multi-Language Card** → Links to FAQ Configuration section
   - English: `/faq#faq-configuration`
   - Russian: `/ru/faq#faq-configuration`
   - Target: FAQ section explaining language configuration

**Implementation Details:**

The links use locale-aware conditional logic:
```erb
<%= link_to (I18n.locale == :ru ? localized_faq_path(locale: :ru, anchor: 'faq-usage') : faq_path(anchor: 'faq-usage')),
    class: "inline-flex items-center gap-2 text-sm text-gray-400 hover:text-emerald-400 transition-colors group/link" do %>
  <span><%= t('demo.instant_detection.learn_more') %></span>
  <svg class="w-4 h-4 transform group-hover/link:translate-x-1 transition-transform">...</svg>
<% end %>
```

**Visual Behavior:**
- Default state: Gray text with arrow icon
- Hover state: Color changes to accent (emerald/cyan/blue), arrow translates right
- Arrow animates on hover with `group-hover/link:translate-x-1`

### 4. Features Section (Bento Grid)

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/views/pages/_features.html.erb`

**Purpose:** Asymmetric bento-grid showcase of key features with unique visual content.

**Updated:** 2025-12-20 - Redesigned with bento grid layout

**Key Features:**
- "Built for Developers" heading
- Asymmetric bento grid layout (3 columns on desktop)
- 6 unique feature cards, each with custom visual content and animations
- Responsive grid that adapts to tablet (2 columns) and mobile (1 column)

**Grid Layout:**
Uses CSS Grid with named template areas for complex asymmetric layout.

**Features & Card Types:**
1. **Cross-Platform** (Large 2x2) - Floating OS icons with orbit animation
2. **Zero Telemetry** (Tall 1x2) - Shield with pulsing wave rings
3. **Instant Detection** (Wide 2x1) - Live typing demo with Stimulus controller
4. **Minimal Footprint** (Small 1x1) - Animated SVG gauge
5. **Fully Configurable** (Wide 2x1) - Terminal mockup with JSON config
6. **Open Source** (Banner 3x1) - GitHub contribution grid

**See Also:** [Landing Page Redesign - December 2025](/Users/johnndolan/Documents/projects/WTFKey/ai_docs/ui/landing-page-redesign-december-2025.md) for detailed documentation of each card.

### Bento Grid Feature Cards

**Directory:** `/Users/johnndolan/Documents/projects/WTFKey/app/views/pages/features/`

**Purpose:** Individual feature card partials with unique visual content.

**Card Files:**
1. `_cross_platform_card.html.erb` - 3 floating OS icons (Windows, macOS, Linux)
2. `_zero_telemetry_card.html.erb` - Shield with 3 pulsing wave rings
3. `_instant_detection_card.html.erb` - Animated typing demo (uses Stimulus)
4. `_minimal_footprint_card.html.erb` - SVG circular gauge (2MB/90%)
5. `_configurable_card.html.erb` - Terminal with JSON config
6. `_open_source_card.html.erb` - GitHub-style contribution graph

**Design Pattern:**
Each card has:
- Unique size class (large/tall/wide/banner)
- Custom visual content demonstrating the feature
- CSS animations specific to that feature
- Glassmorphic background with glow hover
- Responsive behavior

**Common Structure:**
```erb
<div class="bento-card [size-class] [grid-area-class] glow-hover">
  <div class="relative z-10 h-full flex flex-col">
    <h3 class="text-2xl font-bold text-white mb-2">Title</h3>
    <p class="text-gray-400 mb-8">Description</p>
    <div class="flex-1 flex items-center justify-center relative">
      <!-- Unique visual content -->
    </div>
  </div>
</div>
```

**Usage Example:**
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

### 5. FAQ Preview Section

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/views/pages/_faq_preview.html.erb`

**Purpose:** Homepage FAQ section with top 6 questions.

**Key Features:**
- Accordion-style FAQ items
- Stimulus accordion controller
- 6 most common questions
- Link to full FAQ page at bottom

**Questions Included:**
1. How do I install WTFKey?
2. Is it safe to use?
3. Where is the config file located?
4. Can I add more language pairs?
5. How do I exclude specific applications?
6. What's the license?

### FAQ Item Component

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/views/pages/_faq_item.html.erb`

**Purpose:** Reusable accordion item for FAQs.

**Parameters:**
- `question` - Question text
- `answer` - Answer text

**Design:**
- Glass card container
- Clickable question header
- Animated chevron icon (rotates on expand)
- Collapsible answer content
- Border-top on answer section

**Stimulus Integration:**
- `accordion#toggle` action on button
- `icon` target for rotation animation
- `content` target for show/hide

**Usage Example:**
```erb
<%= render "faq_item",
    question: "How do I install WTFKey?",
    answer: "Download the installer for your platform..." %>
```

### 6. Recent Releases Section

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/views/pages/_recent_releases.html.erb`

**Purpose:** Display 3 most recent software releases.

**Key Features:**
- Conditional rendering (only shows if releases exist)
- "Latest Releases" heading
- Large glass cards for each release
- Version badge with gradient styling
- Release date display
- Rendered changelog HTML
- Link to full changelog

**Data Required:**
- `@latest_releases` - Array of Release objects (limited to 3)

**Release Display:**
- Version number in gradient badge
- "Latest" tag on newest release
- Formatted date (e.g., "December 19, 2025")
- Changelog content rendered as HTML

### 7. Full FAQ Page

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/views/pages/faq.html.erb`

**Purpose:** Comprehensive FAQ page with all questions organized by category.

**Updated:** 2025-12-20 - Added anchor navigation support

**Key Features:**
- Full-page layout (not a partial)
- Gradient background (from-black to-gray-950)
- Organized into 5 categories
- Each category has its own accordion controller
- CTA section at bottom
- Anchor navigation for deep linking to specific sections

**Categories:**
1. Installation (💾) - 3 questions
2. Usage (🎯) - 3 questions - **Anchor ID:** `id="faq-usage"`
3. Configuration (⚙️) - 3 questions - **Anchor ID:** `id="faq-configuration"`
4. Security & Privacy (🔒) - 4 questions
5. Additional Help (💬) - 4 questions

**Total Questions:** 17

**Anchor Navigation:**

Two sections have anchor IDs for deep linking from other pages:

1. **Usage Section** (`#faq-usage`)
   - Location: Line 36 in faq.html.erb
   - HTML: `<div id="faq-usage" class="mb-12">`
   - Linked from: Demo section showcase cards (Instant Detection, Smart Correction)
   - Contains: Questions about detection, correction modes, and mode switching

2. **Configuration Section** (`#faq-configuration`)
   - Location: Line 58 in faq.html.erb
   - HTML: `<div id="faq-configuration" class="mb-12">`
   - Linked from: Demo section showcase card (Multi-Language)
   - Contains: Questions about config file location, excluding apps, adding languages

**Usage Example:**
```ruby
# English
link_to "Learn more", faq_path(anchor: 'faq-usage')
# => /faq#faq-usage

# Russian
link_to "Learn more", localized_faq_path(locale: :ru, anchor: 'faq-configuration')
# => /ru/faq#faq-configuration
```

**Browser Behavior:**
When users click a link with an anchor (e.g., `/faq#faq-usage`), the browser will:
1. Navigate to the FAQ page
2. Automatically scroll to the element with `id="faq-usage"`
3. Place that section at or near the top of the viewport

**Bottom CTA:**
- "Still have questions?" section
- Glass card with large padding
- Two CTAs:
  1. Back to Home button (btn-gradient)
  2. GitHub Discussions link (glass-card with border)

## Stimulus Controllers

### Platform Detector Controller

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/javascript/controllers/platform_detector_controller.js`

**Purpose:** Detect user's operating system and update download UI.

**Targets:**
- `mainButton` - Primary download button
- `mainText` - Button text content
- `mainIcon` - Button icon SVG
- `windowsLink` / `macosLink` / `linuxLink` - Platform-specific links

**Methods:**
- `connect()` - Runs detection on component mount
- `detectPlatform()` - Analyzes navigator.userAgent and navigator.platform
- `updateIcon(os)` - Swaps icon SVG based on OS
- `highlightPlatformLink(os)` - Adds styling to current platform link

**Detection Logic:**
```javascript
// macOS
if (platform.includes('mac') || userAgent.includes('mac os'))

// Linux
else if (platform.includes('linux') || userAgent.includes('linux'))

// Windows (default)
else
```

### Typing Demo Controller

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/javascript/controllers/typing_demo_controller.js`

**Purpose:** Animate typing demonstration for Instant Detection feature card.

**Added:** 2025-12-20

**Targets:**
- `wrongText` - Displays incorrect layout text being typed
- `correctText` - Displays corrected text after transformation
- `result` - Output display area

**Values (configurable):**
- `wrong` - Wrong text to type (default: "ghbdtn")
- `correct` - Correct text to show (default: "привет")
- `typingSpeed` - Milliseconds per character (default: 120)
- `pauseDuration` - Pause between cycles in ms (default: 1800)

**Methods:**
- `connect()` - Starts animation on mount
- `disconnect()` - Cleans up timers on unmount
- `startAnimation()` - Initializes animation loop
- `stopAnimation()` - Stops and clears timeouts
- `typeWrongText()` - Types wrong text character-by-character
- `transformText()` - Flash effect and show correct text
- `resetAnimation()` - Fade out and restart loop
- `sleep(ms)` - Promise-based delay helper

**Animation Sequence:**
1. Type wrong text character-by-character (120ms per char)
2. Pause (1800ms)
3. Flash fade-out wrong text (200ms)
4. Show correct text with glow
5. Hold correct text (2700ms)
6. Fade out correct text (300ms)
7. Small pause (800ms)
8. Restart loop

**Usage Example:**
```erb
<div data-controller="typing-demo"
     data-typing-demo-wrong-value="ghbdtn"
     data-typing-demo-correct-value="привет"
     data-typing-demo-typing-speed-value="120"
     data-typing-demo-pause-duration-value="1800">

  <span data-typing-demo-target="wrongText"></span>
  <span data-typing-demo-target="correctText"></span>
  <span data-typing-demo-target="result"></span>
</div>
```

**Performance:**
- Uses async/await with setTimeout for smooth timing
- Properly cleans up timeouts on disconnect
- Checks `isRunning` flag before each animation step

### Accordion Controller

**File:** `/Users/johnndolan/Documents/projects/WTFKey/app/javascript/controllers/accordion_controller.js`

**Purpose:** Handle FAQ accordion expand/collapse behavior.

**Targets:**
- `content` - Collapsible content section
- `icon` - Chevron icon for rotation

**Methods:**
- `connect()` - Closes all items on mount
- `toggle(event)` - Expands/collapses clicked item
- `closeAll()` - Closes all accordion items

**Behavior:**
- Only one item open at a time
- Clicking an open item closes it
- Clicking a closed item opens it and closes others
- Icon rotates 180deg when expanded
- Content has `.expanded` class when open

**CSS Dependency:**
Requires `.accordion-content` CSS for hide/show animation (not defined in current CSS file - may need to be added).

## Component Dependencies

### Required Variables

**Homepage (`pages/index`):**
- `@download_count` - Integer, total downloads
- `@latest_releases` - Array of Release objects (limit: 3)

**FAQ Page (`pages/faq`):**
- No variables required (all content is static)

### Required Routes

```ruby
# In config/routes.rb
root "pages#index"
get "faq", to: "pages#faq"
post "downloads/:platform", to: "downloads#create", as: :download
```

### Required Controllers

```ruby
# PagesController
class PagesController < ApplicationController
  def index
    @download_count = Download.total_count
    @latest_releases = Release.order(released_at: :desc).limit(3)
  end

  def faq
    # No instance variables needed
  end
end

# DownloadsController
class DownloadsController < ApplicationController
  def create
    # Track download by platform
    Download.create(platform: params[:platform])
    # Redirect to actual download file
  end
end
```

## Responsive Behavior

### Mobile (< 768px)
- Header: Shows hamburger menu
- Hero: Smaller text sizes (7xl)
- Features: Single column grid
- FAQ: Full width cards
- Footer: Stacked layout

### Tablet (768px - 1024px)
- Header: Still shows hamburger menu
- Hero: Medium text sizes (8xl)
- Features: 2 column grid
- FAQ: Slightly narrower cards

### Desktop (> 1024px)
- Header: Full navigation visible
- Hero: Largest text sizes (9xl)
- Features: 3 column grid
- FAQ: Optimal reading width

## File Organization

```
app/
├── views/
│   ├── layouts/
│   │   └── application.html.erb          # Main layout
│   ├── shared/
│   │   ├── _header.html.erb              # Fixed header
│   │   └── _footer.html.erb              # Site footer
│   └── pages/
│       ├── index.html.erb                # Homepage (renders partials)
│       ├── faq.html.erb                  # Full FAQ page
│       ├── _hero.html.erb                # Hero section
│       ├── _download_buttons.html.erb    # Download CTAs
│       ├── _demo.html.erb                # Demo section
│       ├── _features.html.erb            # Features grid
│       ├── _feature_card.html.erb        # Feature card partial
│       ├── _faq_preview.html.erb         # FAQ preview section
│       ├── _faq_item.html.erb            # FAQ accordion item
│       └── _recent_releases.html.erb     # Releases section
├── javascript/
│   └── controllers/
│       ├── platform_detector_controller.js
│       └── accordion_controller.js
└── assets/
    └── tailwind/
        └── application.css               # Custom CSS classes
```

## Best Practices

### Adding New Components

1. Create partial in appropriate directory (`shared/` or `pages/`)
2. Use locals for parameters instead of instance variables
3. Follow naming convention: `_component_name.html.erb`
4. Add corresponding Stimulus controller if interactive
5. Document component in this file

### Using Existing Components

1. Render with locals: `<%= render "component", param: value %>`
2. Ensure all required parameters are provided
3. Check responsive behavior on all breakpoints
4. Test keyboard navigation and accessibility

### Styling Guidelines

1. Use Tailwind utility classes first
2. Create custom CSS classes for reusable patterns
3. Follow the design system color palette
4. Maintain consistent spacing (py-24 for sections, p-8 for cards)
5. Use .glass-card and .glow-hover for interactive elements

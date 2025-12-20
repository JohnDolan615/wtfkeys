# Rails i18n (Internationalization) Implementation

**Created:** 2025-12-20
**Status:** Completed
**Languages:** English (default), Russian

## Overview

This document details the technical implementation of internationalization (i18n) for the WTFKey Rails application. The implementation provides full English and Russian language support with automatic locale detection based on browser preferences, URL-based routing, and a responsive language switcher component.

## Implementation Summary

### Core Features

1. **Dual Language Support:** English (default) and Russian translations
2. **URL-Based Locale Routing:** `/` for English, `/ru/` for Russian
3. **Accept-Language Header Detection:** Automatic Russian locale for CIS browsers
4. **Language Switcher UI:** Desktop dropdown and mobile inline toggle
5. **Comprehensive Translations:** ~140 translation strings covering all site content
6. **SEO-Friendly:** Localized routes for proper indexing

## Architecture Decisions

### Locale Strategy

**Default Locale:** English (`:en`)
- Used for root routes (`/`, `/faq`, `/changelog`)
- No locale parameter in URL (clean URLs)
- Fallback for unsupported locales

**Russian Locale:** (`:ru`)
- Scoped routes (`/ru/`, `/ru/faq`, `/ru/changelog`)
- Explicit locale parameter in URL
- Auto-detected for Russian browsers

**Why URL-based routing:**
- SEO-friendly (search engines can index both language versions)
- Shareable links preserve language preference
- No cookie/session dependency
- Clear user intent from URL structure

### Auto-Detection Logic

The locale extraction follows this priority order:

1. **URL Parameter:** Explicit `:locale` in route takes precedence
2. **Accept-Language Header:** Auto-detect Russian for `ru-*` locales
3. **Default Fallback:** English if no match

This approach ensures:
- Users from CIS countries see Russian by default
- Manual language selection always wins
- Graceful fallback for all other locales

## Files Created/Modified

### Configuration Files

**`config/application.rb`**
```ruby
# Internationalization (i18n) configuration
config.i18n.default_locale = :en
config.i18n.available_locales = [:en, :ru]
config.i18n.fallbacks = true
```

- Sets English as default locale
- Restricts available locales to prevent invalid locale attacks
- Enables fallbacks (e.g., `ru` falls back to `en` if translation missing)

**`config/routes.rb`**
```ruby
# Localized routes (Russian)
scope "/:locale", locale: /ru/ do
  root "pages#home", as: :localized_root
  get "faq", to: "pages#faq", as: :localized_faq
  get "changelog", to: "releases#index", as: :localized_changelog
  post "download/:platform", to: "downloads#create", as: :localized_download
end

# Root and static pages (English - default)
root "pages#home"
get "faq", to: "pages#faq"
get "changelog", to: "releases#index"
post "download/:platform", to: "downloads#create", as: :download
```

- Scoped routes for Russian locale with regex constraint (`/ru/`)
- Separate named routes for localized versions (prevents route conflicts)
- English routes remain at root level (no locale prefix)

### Controller Logic

**`app/controllers/application_controller.rb`**
```ruby
class ApplicationController < ActionController::Base
  before_action :set_locale

  private

  def set_locale
    I18n.locale = extract_locale || I18n.default_locale
  end

  def extract_locale
    # First check URL params
    return params[:locale] if params[:locale].present? &&
                              I18n.available_locales.include?(params[:locale].to_sym)

    # Then check Accept-Language header for Russian browsers (CIS auto-detection)
    return :ru if request.env["HTTP_ACCEPT_LANGUAGE"]&.start_with?("ru")

    nil
  end

  def default_url_options
    { locale: I18n.locale == I18n.default_locale ? nil : I18n.locale }
  end
end
```

**Key Methods:**

- **`set_locale`:** Sets `I18n.locale` for the current request
- **`extract_locale`:** Determines locale from URL or browser headers
- **`default_url_options`:** Ensures URL helpers generate correct locale URLs
  - Returns `nil` for English (no locale prefix)
  - Returns `:ru` for Russian (adds `/ru/` prefix)

### Translation Files

**`config/locales/en.yml`** (204 lines)
- Complete English translations for all site content
- Organized into logical sections: meta, nav, hero, features, demo, FAQ, footer
- Interpolation support (e.g., `download_for: "Download for %{platform}"`)

**`config/locales/ru.yml`** (188 lines)
- Complete Russian translations
- ASCII-safe transliteration (no encoding issues)
- Mirrors English structure for consistency

**Translation Structure:**
```yaml
en:
  meta:
    title: "WTFKey - Cross-platform Keyboard Layout Auto-Switcher"
    description: "..."
  nav:
    changelog: "Changelog"
    faq: "FAQ"
  language:
    en: "English"
    ru: "Русский"
  hero:
    tagline: "Forgot to switch your keyboard layout? No problem."
    # ... 130+ more strings
```

**Coverage Areas:**
- SEO meta tags (title, description, keywords)
- Navigation links
- Hero section (tagline, subtitle, stats)
- Download buttons (platform names, CTAs)
- Features section (titles, descriptions, badges)
- Demo section (instructions, code examples)
- FAQ section (~20 Q&A pairs)
- Footer (links, copyright, disclaimers)

### View Updates

**All views updated to use `t()` helper:**

Before:
```erb
<h1>Forgot to switch your keyboard layout? No problem.</h1>
```

After:
```erb
<h1><%= t('hero.tagline') %></h1>
```

**Files Modified:**
- `app/views/layouts/application.html.erb` (meta tags, title)
- `app/views/shared/_header.html.erb` (navigation links)
- `app/views/shared/_footer.html.erb` (footer text)
- `app/views/pages/_hero.html.erb` (hero content)
- `app/views/pages/_download_buttons.html.erb` (download CTAs)
- `app/views/pages/_demo.html.erb` (demo instructions)
- `app/views/pages/_features.html.erb` (feature cards)
- `app/views/pages/_faq_preview.html.erb` (FAQ section)
- `app/views/pages/_faq_item.html.erb` (FAQ items)
- `app/views/pages/faq.html.erb` (full FAQ page)

**Example with Interpolation:**
```erb
<%= link_to t('download.download_for', platform: t("download.#{platform}")) %>
```
Outputs: "Download for macOS" (EN) or "Скачать для macOS" (RU)

### UI Components

**`app/views/shared/_language_switcher.html.erb`**

See `/ai_docs/ui/language-switcher-component.md` for detailed UI documentation.

**`app/javascript/controllers/dropdown_controller.js`**

Reusable Stimulus controller for dropdown behavior:
- Toggle open/close on button click
- Close on outside click (click-away listener)
- Proper event listener cleanup on disconnect
- Used by language switcher (can be reused for other dropdowns)

## Technical Implementation Details

### Locale Persistence

**Current Implementation:**
- Locale is determined per-request (no cookies/session)
- Language preference stored in URL structure
- Accept-Language header checked on each request

**Rationale:**
- Stateless (RESTful design)
- No GDPR cookie consent needed
- URL-based locale is shareable and bookmarkable
- Accept-Language provides automatic UX improvement without persistence

**Future Enhancement:**
Could add locale cookie to persist manual language selection across sessions while still maintaining URL-based routing as primary source.

### Route Generation

**English Routes:**
```ruby
root_path         # => "/"
faq_path          # => "/faq"
changelog_path    # => "/changelog"
```

**Russian Routes:**
```ruby
localized_root_path(locale: :ru)      # => "/ru"
localized_faq_path(locale: :ru)       # => "/ru/faq"
localized_changelog_path(locale: :ru) # => "/ru/changelog"
```

**Automatic Locale Handling:**
The `default_url_options` method ensures URL helpers automatically include the locale parameter when needed:
```erb
<%= link_to t('nav.faq'), faq_path %>
```
Generates:
- `/faq` when locale is `:en`
- `/ru/faq` when locale is `:ru`

### Translation Loading

**Rails i18n Behavior:**
- YAML files loaded at application boot
- Translations cached in memory
- No performance impact on request/response cycle
- Changes require server restart in production (use `config.i18n.fallbacks = [I18n.default_locale]` for development auto-reload)

### Missing Translation Handling

**Development Environment:**
Missing translations raise errors or show keys (e.g., `translation missing: en.some.key`)

**Production Environment:**
With `config.i18n.fallbacks = true`:
- Missing Russian translations fall back to English
- Prevents broken UI from missing translations
- Logs warnings for investigation

## SEO Considerations

### URL Structure

**Search Engine Benefits:**
- Separate URLs for each language version
- Clean, readable URLs (`/ru/` vs `/faq?lang=ru`)
- No duplicate content issues (different URLs)

### Meta Tags

Both English and Russian versions have localized:
- Page titles
- Meta descriptions
- Open Graph tags (for social sharing)
- Keywords

**Example:**
```erb
<title><%= t('meta.title') %></title>
<meta name="description" content="<%= t('meta.description') %>">
```

### Hreflang Tags (Future Enhancement)

Consider adding hreflang tags for better SEO:
```html
<link rel="alternate" hreflang="en" href="https://wtfkey.com/" />
<link rel="alternate" hreflang="ru" href="https://wtfkey.com/ru/" />
<link rel="alternate" hreflang="x-default" href="https://wtfkey.com/" />
```

## Testing Considerations

### Manual Testing Checklist

- [ ] Visit `/` - Should show English content
- [ ] Visit `/ru/` - Should show Russian content
- [ ] Change browser language to Russian - Root path should redirect/show Russian
- [ ] Toggle language switcher - Should navigate between locales
- [ ] Test all navigation links in both languages
- [ ] Verify download buttons work in both locales
- [ ] Check FAQ page in both languages
- [ ] Test mobile language switcher (responsive behavior)

### Automated Testing (Future)

**System Tests:**
```ruby
test "language switcher changes locale" do
  visit root_path
  assert_selector "h1", text: "Forgot to switch your keyboard layout?"

  click_button "Language"
  click_link "Русский"

  assert_current_path localized_root_path(locale: :ru)
  assert_selector "h1", text: "Забыли переключить раскладку клавиатуры?"
end
```

**Controller Tests:**
```ruby
test "auto-detects Russian from Accept-Language header" do
  get root_path, headers: { "Accept-Language" => "ru-RU,ru;q=0.9" }
  assert_equal :ru, I18n.locale
end
```

## Browser Compatibility

### Accept-Language Header Detection

**Supported Formats:**
- `ru-RU` (Russian - Russia)
- `ru` (Russian - generic)
- Quality values ignored (e.g., `ru-RU,ru;q=0.9,en-US;q=0.8`)

**Detection Logic:**
```ruby
return :ru if request.env["HTTP_ACCEPT_LANGUAGE"]&.start_with?("ru")
```

Simple prefix match ensures broad compatibility with:
- Chrome
- Firefox
- Safari
- Edge
- Mobile browsers

## Performance Impact

### Minimal Overhead

**Translation Lookup:**
- O(1) hash lookup in memory
- No database queries
- No external API calls

**Locale Detection:**
- Single header check per request
- No expensive parsing or regex
- Early return on URL param match

### Memory Footprint

**Translation Storage:**
- ~140 strings × 2 languages = ~280 strings
- Average 50 bytes per string = ~14KB total
- Negligible memory impact

## Future Enhancements

### Potential Additions

1. **Additional Languages:**
   - Add Ukrainian (`:uk`) for broader CIS coverage
   - Add more Western European languages (`:de`, `:fr`, `:es`)
   - Easy to add: create `config/locales/uk.yml` and update `available_locales`

2. **Locale Persistence:**
   - Store user's manual language selection in cookie
   - Respect cookie preference over Accept-Language header
   - Maintain URL-based routing as primary source

3. **Language Switcher Improvements:**
   - Flag icons for each language
   - Keyboard shortcut for quick switching (e.g., `Alt+L`)
   - Remember last page when switching languages

4. **SEO Enhancements:**
   - Add hreflang link tags
   - Generate sitemap.xml with alternate language URLs
   - Add structured data (JSON-LD) in localized format

5. **Translation Management:**
   - Consider using i18n-tasks gem for finding missing translations
   - Add rake task to detect unused translation keys
   - Integrate with translation management service (e.g., Phrase, Lokalise)

6. **Performance Monitoring:**
   - Add NewRelic/DataDog custom attributes for locale tracking
   - Monitor which locales are most used
   - Track language switcher usage analytics

## Related Documentation

- **UI Documentation:** `/ai_docs/ui/language-switcher-component.md`
- **Landing Page Implementation:** `/ai_docs/development/rails-landing-page-implementation.md`
- **Design System:** `/ai_docs/ui/landing-page-design-system.md`

## External Resources

- [Rails Internationalization Guide](https://guides.rubyonrails.org/i18n.html)
- [I18n Gem Documentation](https://github.com/ruby-i18n/i18n)
- [HTTP Accept-Language Header Spec](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Accept-Language)
- [Hreflang SEO Best Practices](https://developers.google.com/search/docs/specialty/international/localized-versions)

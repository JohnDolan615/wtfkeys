# WTFKey Desktop Documentation

**Version:** 1.0.0-phase2 (Phase 1 Complete, Phase 2: 50% Complete)
**Last Updated:** December 19, 2025

## Documentation Structure

This documentation is organized into three main categories:

### /development - Technical Documentation
Technical specifications, architecture details, and implementation references for developers working on the codebase.

### /ui - User Interface Documentation
UI/UX specifications, design decisions, and component documentation for understanding the user-facing aspects.

### /business - Product & Business Documentation
Product strategy, market analysis, roadmap, and business considerations.

---

## Quick Start

**New to the project?** Start here:
1. Read [Product Overview](/business/product-overview-phase1.md) - understand what WTFKey does and why
2. Review [Architecture Overview](/development/architecture-overview.md) - understand how it works
3. Check [Phase 1 Completion Report](/development/phase-1-mvp-completion.md) - see what's been built

**Contributing to development?** Read:
1. [Architecture Overview](/development/architecture-overview.md)
2. [Implementation Reference](/development/implementation-reference.md)
3. [Phase 2 Progress](/development/phase-2-progress.md)
4. [System Tray Specification](/ui/system-tray-specification.md)

---

## Documentation Index

### Development Documentation

#### [Phase 2 Progress Report](development/phase-2-progress.md)
**Status:** Phase 2 In Progress (5/10 tasks, 50%)
**Content:**
- GO-017 (Settings Window) - Complete implementation with 5-tab interface
- GO-018 (Popup Mode) - Complete with cursor positioning and channel-based results
- GO-019 (App Exclusions) - Complete with foreground detection and exclusion checking
- GO-020 (macOS Keyboard Hook) - Complete with CGEventTap and Accessibility permissions
- GO-021 (Linux Keyboard Hook) - Complete with X11 XRecord extension
- Updated main.go integration with live config reload
- Full cross-platform keyboard monitoring (Windows, macOS, Linux)
- Testing status and known limitations
- Remaining Phase 2 tasks and roadmap

**When to read:** For current development status, when working on Phase 2 features, or understanding recent changes

---

#### [Phase 1 MVP Completion Report](development/phase-1-mvp-completion.md)
**Status:** Phase 1 Complete (16/16 tasks, 100%)
**Content:**
- Complete feature breakdown for all 16 tasks
- Implementation details for GO-015 (System Tray) and GO-016 (Main Integration)
- Technical stack and dependencies (Fyne v2, Go 1.25.5)
- Platform support matrix (Windows full, macOS/Linux stubs)
- Testing status and known limitations
- Next steps for Phase 2+

**When to read:** After completing Phase 1, before starting Phase 2, or when onboarding new developers

---

#### [Architecture Overview](development/architecture-overview.md)
**Content:**
- High-level system architecture with diagrams
- Complete package structure and responsibilities
- Core component descriptions (config, keyboard, switcher, ui)
- Data flow diagrams (auto mode, hotkey mode)
- Concurrency model (goroutines, channels, synchronization)
- Platform abstraction strategy (build tags)
- Dependencies and rationale
- Error handling strategy
- Testing approach
- Performance considerations
- Security considerations
- Extensibility patterns

**When to read:** Before making architectural changes, when adding new components, or when planning cross-platform implementations

---

#### [Implementation Reference](development/implementation-reference.md)
**Content:**
- Task completion summary table (all 16 tasks)
- Key implementation patterns (platform abstraction, callbacks, event channels, graceful shutdown)
- Critical implementation details for each major component
- Code snippets for common patterns
- Testing coverage and checklist
- Configuration reference
- Common issues and solutions
- Future implementation notes (macOS, Linux, Settings UI)

**When to read:** During active development, when debugging specific components, or when implementing similar patterns in new code

---

### UI Documentation

#### [Settings Window Specification](ui/settings-window-specification.md)
**Status:** Implemented (GO-017)
**Content:**
- Design philosophy and UX goals
- 5-tab interface (General, Languages, Behavior, Exclusions, About)
- Complete widget reference and bindings
- Save/cancel pattern and config persistence
- Live config reload without restart
- Integration with main application
- Validation and error handling
- Future enhancements and customization
- Testing guidelines

**When to read:** When modifying settings UI, adding new config options, or understanding user-facing configuration

---

#### [Popup Mode Specification](ui/popup-mode-specification.md)
**Status:** Implemented (GO-018)
**Content:**
- Design philosophy and use cases
- PopupManager architecture with channel-based results
- CursorLocator interface and platform implementations
- UI design and interaction model
- Windows cursor positioning (Win32 API)
- Timeout management and keyboard shortcuts
- Integration with buffer callback
- Concurrency model and thread safety
- Known limitations and future enhancements
- Testing guidelines

**When to read:** When modifying popup behavior, implementing cursor positioning on other platforms, or understanding async result patterns

---

#### [System Tray Specification](ui/system-tray-specification.md)
**Content:**
- Design philosophy (minimal, non-intrusive, quick access)
- UI components (tray icon, menu structure, menu items)
- Technical implementation (TrayManager structure, state management, callback architecture)
- Platform behavior (Windows, macOS, Linux)
- User interaction flows
- Integration with main application
- Future enhancements (icon states, notifications, shortcuts)
- Accessibility considerations
- Testing recommendations
- Known issues and limitations
- Code organization

**When to read:** When modifying tray UI, planning UI enhancements, or implementing new menu items

---

### Business Documentation

#### [Product Overview - Phase 1](business/product-overview-phase1.md)
**Content:**
- Problem statement (wrong layout typing pain)
- Solution overview (automatic detection and correction)
- Target audience (multilingual professionals)
- Competitive landscape (Punto Switcher, Caramba, etc.)
- Feature breakdown (Phase 1 MVP)
- User journey (installation, first use, daily usage)
- Value proposition (time savings, frustration reduction)
- Pricing strategy (freemium model, future considerations)
- Go-to-market strategy (early adopters, growth, scale)
- Success metrics (acquisition, engagement, retention)
- Roadmap highlights (Phase 2, 3, 4)
- Risk analysis (technical, market, privacy/security)
- Investment and resources
- Sustainability model

**When to read:** For product decisions, marketing materials, investor pitches, or strategic planning

---

## Phase 1 MVP Summary

### What Was Built

**16 completed tasks across 4 major areas:**

1. **Configuration System (GO-001 to GO-003)**
   - YAML-based configuration
   - Platform-specific paths
   - Defaults and validation

2. **Keyboard Integration (GO-004 to GO-006, GO-013 to GO-014)**
   - Low-level keyboard hook (Windows full, macOS/Linux stubs)
   - Global hotkey support
   - Event streaming architecture

3. **Layout Detection & Replacement (GO-007 to GO-012)**
   - Dictionary-based wrong layout detection
   - Character mapping and conversion
   - Text replacement via input simulation
   - Smart input buffering with word boundaries

4. **User Interface (GO-015 to GO-016)**
   - System tray with Fyne v2 (cross-platform)
   - Enable/disable toggle
   - Settings placeholder
   - Graceful shutdown
   - Main application orchestration

### Key Features

- **Two Operating Modes:** Auto (automatic correction) and Hotkey (manual trigger)
- **Full Windows Support:** Keyboard hook, text replacement, hotkey handling
- **Cross-Platform Tray:** Works on Windows, macOS, Linux (via Fyne v2)
- **Clean Architecture:** Modular, testable, extensible
- **Privacy-First:** Local processing, no telemetry, open-source ready

### Platform Status

| Feature | Windows | macOS | Linux |
|---------|---------|-------|-------|
| System Tray | ✓ | ✓ | ✓ |
| Keyboard Hook | ✓ | ✓ (GO-020) | ✓ (GO-021) |
| Text Replacement | ✓ | Stub | Stub |
| Hotkey Handler | ✓ | Stub | Stub |
| Config System | ✓ | ✓ | ✓ |
| Detection Logic | ✓ | ✓ | ✓ |
| Settings Window | ✓ | ✓ | ✓ |
| Popup Mode | ✓ | ✓ | ✓ |
| App Exclusions | ✓ | Stub | Stub |

**Note:** Keyboard hooks now fully implemented on all three platforms. Text replacement (Replacer) pending for macOS and Linux.

---

## Technology Stack

### Core
- **Language:** Go 1.25.5
- **Platform:** Desktop (Windows, macOS, Linux)
- **UI Framework:** Fyne v2.7.1

### Dependencies
- `fyne.io/fyne/v2` - Cross-platform UI and system tray
- `golang.org/x/sys` - Windows API bindings
- `gopkg.in/yaml.v3` - Configuration parsing

### Development Tools
- **Version Control:** Git
- **Testing:** Go standard testing package
- **Build:** Go toolchain (cross-compilation support)

---

## Project Status

**Phase 1:** ✓ COMPLETE (16/16 tasks, 100%)
**Phase 2:** IN PROGRESS (5/10 tasks, 50%)
**Overall Progress:** 21/46 tasks (46%)

### Recently Completed (Phase 2)

**GO-017: Settings Window** ✓
- Full-featured 5-tab configuration UI
- Live config reload without restart
- Save/cancel with YAML persistence

**GO-018: Popup Mode** ✓
- Confirmation popup with user control
- Channel-based async result pattern
- Windows cursor positioning
- Configurable timeout (1-10 seconds)

**GO-019: App Exclusions** ✓
- Foreground app detection (Windows)
- Thread-safe exclusion checking
- Default exclusions for IDEs and terminals
- Live exclusion list updates

**GO-020: macOS Keyboard Hook** ✓
- CGEventTap for global event monitoring
- Accessibility permission handling
- CFRunLoop integration in dedicated goroutine
- Full Unicode character support

**GO-021: Linux Keyboard Hook** ✓
- X11 XRecord extension (no root required)
- Dual display pattern (control + data)
- Wayland detection with clear error messages
- XWayland compatibility

### Next Milestones

**Phase 2 Remaining:**
- macOS text replacement (GO-022)
- Linux text replacement (GO-023)
- Cross-platform installers (GO-024)
- Auto-start configuration (GO-025)
- Additional language support (GO-026)

**Phase 3+ Goals:**
- Advanced features (statistics, ML detection)
- Enterprise features (team management)
- Plugin system
- Cloud sync

---

## Documentation Maintenance

### When to Update Documentation

**After Feature Completion:**
- Update implementation reference with new patterns
- Add UI specs if user-facing changes
- Update architecture if structural changes

**After Major Milestones:**
- Update phase completion reports
- Refresh product overview with new features
- Update platform support matrices

**Before Releases:**
- Review all docs for accuracy
- Update version numbers
- Add release-specific notes

### Documentation Standards

**Technical Docs:**
- Include code examples
- Reference specific files and line numbers
- Explain "why" not just "what"
- Keep diagrams up to date

**UI Docs:**
- Include user interaction flows
- Document design decisions
- Show before/after for changes
- Consider accessibility

**Business Docs:**
- Use data and metrics where possible
- Include market research and user feedback
- Update competitive analysis regularly
- Track roadmap progress

---

## Getting Help

### Questions About Code?
1. Check [Implementation Reference](development/implementation-reference.md) for patterns
2. Review [Architecture Overview](development/architecture-overview.md) for design decisions
3. Look at unit tests for usage examples
4. Check git history for context

### Questions About Features?
1. Read [Product Overview](business/product-overview-phase1.md) for strategy
2. Check [Phase 1 Completion](development/phase-1-mvp-completion.md) for current state
3. Review roadmap for future plans

### Questions About UI/UX?
1. Read [System Tray Specification](ui/system-tray-specification.md)
2. Check user interaction flows
3. Review accessibility considerations

---

## Contributing to Documentation

### Adding New Documents

**Development Docs:**
- Place in `/development/`
- Use clear, descriptive filenames
- Update this index
- Include code examples

**UI Docs:**
- Place in `/ui/`
- Include interaction flows
- Document design rationale
- Add screenshots/diagrams when helpful

**Business Docs:**
- Place in `/business/`
- Focus on strategy and decisions
- Include metrics and data
- Update competitive analysis

### Updating Existing Documents

1. Increment "Last Updated" date
2. Add version number if major changes
3. Mark deprecated information clearly
4. Maintain consistent formatting
5. Update related documents if needed

---

## Document Version History

| Date | Document | Change | Author |
|------|----------|--------|--------|
| 2025-12-19 | All | Initial documentation for Phase 1 MVP completion | AI Documentation Manager |
| 2025-12-19 | README.md | Created documentation index and navigation | AI Documentation Manager |
| 2025-12-19 | phase-2-progress.md | Documented GO-017 and GO-018 completion | AI Documentation Manager |
| 2025-12-19 | settings-window-specification.md | Complete UI specification for settings window | AI Documentation Manager |
| 2025-12-19 | popup-mode-specification.md | Complete specification for popup mode | AI Documentation Manager |
| 2025-12-19 | README.md | Updated for Phase 2 progress (18/46 tasks, 39%) | AI Documentation Manager |
| 2025-12-19 | phase-2-progress.md | Documented GO-019 (App Exclusions) completion | AI Documentation Manager |
| 2025-12-19 | architecture-overview.md | Added foreground detection and exclusion checking components | AI Documentation Manager |
| 2025-12-19 | implementation-reference.md | Added GO-019 implementation patterns and details | AI Documentation Manager |
| 2025-12-19 | README.md | Updated for GO-019 completion (19/46 tasks, 41%) | AI Documentation Manager |
| 2025-12-19 | phase-2-progress.md | Documented GO-020 (macOS Hook) and GO-021 (Linux Hook) completion | AI Documentation Manager |
| 2025-12-19 | architecture-overview.md | Updated platform support matrix for keyboard hooks | AI Documentation Manager |
| 2025-12-19 | README.md | Updated for GO-020/GO-021 completion (21/46 tasks, 46%) | AI Documentation Manager |

---

## Quick Links

**Most Referenced:**
- [Phase 2 Progress](development/phase-2-progress.md) - Current work
- [Architecture Overview](development/architecture-overview.md)
- [Implementation Reference](development/implementation-reference.md)
- [Phase 1 Completion](development/phase-1-mvp-completion.md)

**For Planning:**
- [Product Overview](business/product-overview-phase1.md)
- [Phase 2 Progress](development/phase-2-progress.md)

**For UI Development:**
- [Settings Window Spec](ui/settings-window-specification.md)
- [Popup Mode Spec](ui/popup-mode-specification.md)
- [System Tray Spec](ui/system-tray-specification.md)

**For Development:**
- [Implementation Patterns](development/implementation-reference.md#key-implementation-patterns)
- [Testing Checklist](development/implementation-reference.md#manual-testing-checklist)
- [Common Issues](development/implementation-reference.md#common-issues--solutions)

---

## License

Documentation follows the same license as the WTFKey project.

---

**Last Updated:** December 19, 2025
**Documentation Version:** 1.3 (Phase 1 Complete, Phase 2 50% - GO-017 through GO-021)

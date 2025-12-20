# WTFKey Tasks Index

Полный список задач для разработки WTFKey, разбитый на фазы.

## Summary

| Phase | Category | Tasks | Status |
|-------|----------|-------|--------|
| 1 | Go Desktop MVP | 16 tasks | 14/16 Complete |
| 2 | Go Desktop Polish | 7 tasks | Pending |
| 3 | Rails Landing | 15 tasks | Pending |
| 4 | Release & CI/CD | 8 tasks | Pending |
| **Total** | | **46 tasks** | **14/46 Complete** |

---

## Phase 1: Go Desktop MVP

Core functionality for the desktop application.

| ID | Task | Priority | Complexity | Status | File |
|----|------|----------|------------|--------|------|
| GO-001 | Project Setup | Critical | Low | ✅ | [001-project-setup.md](go-desktop/001-project-setup.md) |
| GO-002 | Config Schema | Critical | Low | ✅ | [002-config-schema.md](go-desktop/002-config-schema.md) |
| GO-003 | Config Path | Critical | Low | ✅ | [003-config-path.md](go-desktop/003-config-path.md) |
| GO-004 | Config Load/Save | Critical | Low | ✅ | [004-config-load-save.md](go-desktop/004-config-load-save.md) |
| GO-005 | Keyboard Mapping RU↔EN | Critical | Low | ✅ | [005-keyboard-mapping-ru-en.md](go-desktop/005-keyboard-mapping-ru-en.md) |
| GO-006 | Layout Converter | Critical | Low | ✅ | [006-layout-converter.md](go-desktop/006-layout-converter.md) |
| GO-007 | Dictionary Files | Critical | Low | ✅ | [007-dictionary-files.md](go-desktop/007-dictionary-files.md) |
| GO-008 | Dictionary Loader | Critical | Low | ✅ | [008-dictionary-loader.md](go-desktop/008-dictionary-loader.md) |
| GO-009 | Wrong Layout Detector | Critical | Medium | ✅ | [009-wrong-layout-detector.md](go-desktop/009-wrong-layout-detector.md) |
| GO-010 | Keyboard Hook Interface | Critical | Low | ✅ | [010-keyboard-hook-interface.md](go-desktop/010-keyboard-hook-interface.md) |
| GO-011 | Keyboard Hook - Windows | Critical | High | ✅ | [011-keyboard-hook-windows.md](go-desktop/011-keyboard-hook-windows.md) |
| GO-012 | Text Replacer | Critical | Medium | ✅ | [012-text-replacer.md](go-desktop/012-text-replacer.md) |
| GO-013 | Input Buffer | Critical | Medium | ✅ | [013-input-buffer.md](go-desktop/013-input-buffer.md) |
| GO-014 | Hotkey Handler | High | Medium | ✅ | [014-hotkey-handler.md](go-desktop/014-hotkey-handler.md) |
| GO-015 | System Tray Basic | High | Medium | 🔄 | [015-system-tray-basic.md](go-desktop/015-system-tray-basic.md) |
| GO-016 | Main Integration | Critical | Medium | 🔄 | [016-main-integration.md](go-desktop/016-main-integration.md) |

---

## Phase 2: Go Desktop Polish

Enhanced features and cross-platform support.

| ID | Task | Priority | Complexity | File |
|----|------|----------|------------|------|
| GO-017 | Settings Window (Fyne) | High | Medium | [017-settings-window.md](go-desktop/017-settings-window.md) |
| GO-018 | Popup Mode | High | High | [018-popup-mode.md](go-desktop/018-popup-mode.md) |
| GO-019 | App Exclusions | Medium | Medium | [019-app-exclusions.md](go-desktop/019-app-exclusions.md) |
| GO-020 | Keyboard Hook - macOS | High | High | [020-keyboard-hook-darwin.md](go-desktop/020-keyboard-hook-darwin.md) |
| GO-021 | Keyboard Hook - Linux | Medium | High | [021-keyboard-hook-linux.md](go-desktop/021-keyboard-hook-linux.md) |
| GO-022 | Tray Icons | Low | Low | [022-tray-icons.md](go-desktop/022-tray-icons.md) |
| GO-023 | Notifications | Low | Low | [023-notifications.md](go-desktop/023-notifications.md) |

---

## Phase 3: Rails Landing Page

Marketing website and download portal.

| ID | Task | Priority | Complexity | File |
|----|------|----------|------------|------|
| RAILS-001 | Rails Setup | Critical | Low | [001-rails-setup.md](rails-site/001-rails-setup.md) |
| RAILS-002 | Download Model | Critical | Low | [002-download-model.md](rails-site/002-download-model.md) |
| RAILS-003 | Release Model | Critical | Low | [003-release-model.md](rails-site/003-release-model.md) |
| RAILS-004 | Pages Controller | Critical | Low | [004-pages-controller.md](rails-site/004-pages-controller.md) |
| RAILS-005 | Downloads Controller | Critical | Low | [005-downloads-controller.md](rails-site/005-downloads-controller.md) |
| RAILS-006 | Releases Controller | Medium | Low | [006-releases-controller.md](rails-site/006-releases-controller.md) |
| RAILS-007 | Layout Template | Critical | Low | [007-layout-template.md](rails-site/007-layout-template.md) |
| RAILS-008 | Hero Section | Critical | Low | [008-hero-section.md](rails-site/008-hero-section.md) |
| RAILS-009 | Download Buttons | Critical | Medium | [009-download-buttons.md](rails-site/009-download-buttons.md) |
| RAILS-010 | Demo Section | Medium | Low | [010-demo-section.md](rails-site/010-demo-section.md) |
| RAILS-011 | Features Section | Medium | Low | [011-features-section.md](rails-site/011-features-section.md) |
| RAILS-012 | FAQ Section | Medium | Medium | [012-faq-section.md](rails-site/012-faq-section.md) |
| RAILS-013 | Recent Releases | Low | Low | [013-recent-releases.md](rails-site/013-recent-releases.md) |
| RAILS-014 | Full FAQ Page | Low | Low | [014-faq-page.md](rails-site/014-faq-page.md) |
| RAILS-015 | Kamal Setup | High | Medium | [015-kamal-setup.md](rails-site/015-kamal-setup.md) |

---

## Phase 4: Release & CI/CD

Build automation, testing, and deployment.

| ID | Task | Priority | Complexity | File |
|----|------|----------|------------|------|
| REL-001 | GoReleaser Config | Critical | Medium | [001-goreleaser-config.md](release/001-goreleaser-config.md) |
| REL-002 | GitHub Actions - Go | Critical | Medium | [002-github-actions-go.md](release/002-github-actions-go.md) |
| REL-003 | GitHub Actions - Release | Critical | Medium | [003-github-actions-release.md](release/003-github-actions-release.md) |
| REL-004 | GitHub Actions - Rails | High | Medium | [004-github-actions-rails.md](release/004-github-actions-rails.md) |
| REL-005 | GitHub Actions - Deploy | Medium | Medium | [005-github-actions-deploy.md](release/005-github-actions-deploy.md) |
| REL-006 | README | High | Low | [006-readme.md](release/006-readme.md) |
| REL-007 | License File | Critical | Low | [007-license-file.md](release/007-license-file.md) |
| REL-008 | Hetzner Setup | High | Medium | [008-hetzner-setup.md](release/008-hetzner-setup.md) |

---

## Recommended Execution Order

### Week 1-2: Go MVP
1. GO-001 → GO-004 (Config system)
2. GO-005 → GO-006 (Layout conversion)
3. GO-007 → GO-009 (Dictionary & detection)
4. GO-010 → GO-011 (Keyboard hooks - Windows)
5. GO-012 → GO-014 (Replacement & hotkey)
6. GO-015 → GO-016 (Tray & integration)

### Week 3: Go Polish + Rails Start
1. GO-017 → GO-018 (Settings & popup)
2. GO-019 (Exclusions)
3. RAILS-001 → RAILS-003 (Rails models)

### Week 4: Rails & macOS
1. GO-020 (macOS hook)
2. RAILS-004 → RAILS-009 (Controllers & hero)
3. RAILS-010 → RAILS-014 (Content sections)

### Week 5: Release
1. REL-001 → REL-003 (GoReleaser & CI)
2. REL-004 → REL-005 (Rails CI)
3. RAILS-015, REL-008 (Deployment)
4. REL-006 → REL-007 (Documentation)
5. GO-021 → GO-023 (Linux & polish)

---

## Tech Stack Reference

### Go Desktop
- Go 1.22+
- Fyne v2 (GUI)
- gopkg.in/yaml.v3 (Config)
- golang.org/x/sys (System APIs)

### Rails Site
- Rails 8.1 / Ruby 3.4.7
- SQLite3
- Tailwind CSS
- Stimulus
- Kamal 2

---

## Notes

- Each task file is self-contained with acceptance criteria, implementation details, and dependencies
- Start with Phase 1 (Go MVP) to get a working prototype
- Rails site can be developed in parallel once Go MVP is functional
- All tasks are designed to be small (1-4 hours each)

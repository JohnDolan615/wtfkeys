# WTFKey — Product Requirements Document

**Version:** 1.0  
**Author:** johndolan615  
**License:** PolyForm Noncommercial 1.0.0  
**Domain:** wtfkey.com  
**Repository:** github.com/johndolan615/wtfkey

---

## Overview

**WTFKey** — кроссплатформенная source-available утилита для автоматического определения и исправления текста, набранного в неправильной раскладке клавиатуры.

### Problem
Пользователь печатает "ghbdtn" вместо "привет" потому что забыл переключить раскладку. Приходится удалять и перепечатывать.

### Solution
WTFKey определяет бессмысленный текст, предлагает замену через popup или заменяет по hotkey.

### Competitors
| Product | Platform | License | Issues |
|---------|----------|---------|--------|
| Punto Switcher | Windows | Closed | Яндекс телеметрия, bloatware |
| Caramba Switcher | macOS | Paid | Только Mac, платный |
| xneur | Linux | GPL | Заброшен |

### WTFKey Advantages
- Source-available (PolyForm Noncommercial)
- Cross-platform (Win/Mac/Linux)
- Zero telemetry, zero ads
- Minimal footprint (~10MB)

---

## Repository Structure

**Monorepo** — весь проект в одном репозитории.
```
wtfkey/
├── README.md
├── LICENSE                      # PolyForm Noncommercial 1.0.0
│
├── desktop/                     # Go приложение
│   ├── main.go
│   ├── go.mod
│   ├── go.sum
│   ├── .goreleaser.yaml
│   ├── config/
│   │   ├── config.go
│   │   └── defaults.go
│   ├── keyboard/
│   │   ├── hook.go              # Interface
│   │   ├── hook_windows.go      # Windows: SetWindowsHookEx
│   │   ├── hook_darwin.go       # macOS: CGEventTap
│   │   └── hook_linux.go        # Linux: X11 XRecord
│   ├── switcher/
│   │   ├── detector.go          # Wrong layout detection
│   │   ├── converter.go         # Layout conversion
│   │   └── replacer.go          # Text replacement
│   ├── dictionary/
│   │   ├── loader.go
│   │   └── checker.go
│   ├── ui/
│   │   ├── tray.go              # System tray
│   │   ├── popup.go             # Replacement popup
│   │   └── settings.go          # Settings window (Fyne)
│   ├── assets/
│   │   ├── icon.png
│   │   ├── icon_disabled.png
│   │   └── dictionaries/
│   │       ├── ru_common.txt    # 10k Russian words
│   │       └── en_common.txt    # 10k English words
│   └── layouts/
│       └── ru_en.yaml           # Keyboard mapping
│
├── site/                        # Rails лендинг
│   ├── Gemfile
│   ├── Dockerfile
│   ├── app/
│   │   ├── controllers/
│   │   │   ├── pages_controller.rb
│   │   │   ├── downloads_controller.rb
│   │   │   └── releases_controller.rb
│   │   ├── models/
│   │   │   ├── download.rb
│   │   │   └── release.rb
│   │   ├── views/
│   │   │   ├── layouts/application.html.erb
│   │   │   ├── pages/
│   │   │   │   ├── home.html.erb
│   │   │   │   └── _faq.html.erb
│   │   │   └── releases/index.html.erb
│   │   └── javascript/controllers/
│   │       ├── platform_detector_controller.js
│   │       └── accordion_controller.js
│   ├── config/
│   │   ├── routes.rb
│   │   ├── database.yml
│   │   └── deploy.yml           # Kamal config
│   ├── db/migrate/
│   └── public/images/
│       └── demo.gif
│
└── docs/
    ├── PRD.md                   # This file
    ├── WTFKEY-GO-SKILL.md
    └── WTFKEY-RAILS-SKILL.md
```

---

## Part 1: Desktop Application (Go)

**Location:** `desktop/`

### Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.22+ |
| GUI | Fyne v2 |
| System tray | Fyne built-in |
| Keyboard hooks | Platform-specific |
| Config | YAML (gopkg.in/yaml.v3) |
| Build | GoReleaser |

### Features

#### F1: Keyboard Input Monitoring
**Description:** Перехват ввода с клавиатуры на системном уровне.

**Acceptance Criteria:**
- [ ] Приложение получает все keystrokes в любом приложении
- [ ] Работает в фоне (system tray)
- [ ] CPU usage <1% в idle
- [ ] Input latency <10ms

**Platform Implementation:**
| OS | API |
|----|-----|
| Windows | SetWindowsHookEx + WH_KEYBOARD_LL |
| macOS | CGEventTap (requires Accessibility permission) |
| Linux | X11 XRecord или /dev/input |

---

#### F2: Layout Detection
**Description:** Определение что текст набран в неправильной раскладке.

**Acceptance Criteria:**
- [ ] Определяет "ghbdtn" как русский текст в EN раскладке
- [ ] Работает для любой пары языков из конфига
- [ ] Точность >95% на словах >3 символов
- [ ] Минимальная длина слова настраивается (default: 3)

**Algorithm:**
```
func detectWrongLayout(input string) (bool, string):
    if len(input) < minWordLength:
        return false, ""
    
    currentLayout = getSystemLayout()
    converted = convertLayout(input, currentLayout → targetLayout)
    
    if isDictionaryWord(converted) AND NOT isDictionaryWord(input):
        return true, converted
    
    return false, ""
```

**Data Files:**
- `desktop/assets/dictionaries/ru_common.txt` — 10,000 frequent Russian words
- `desktop/assets/dictionaries/en_common.txt` — 10,000 frequent English words
- `desktop/layouts/ru_en.yaml` — key mapping RU↔EN

---

#### F3: Text Replacement
**Description:** Замена неправильного текста на исправленный.

**Modes:**
| Mode | Behavior | Default |
|------|----------|---------|
| **popup** | Shows popup with suggestion, Enter to confirm | ✅ Yes |
| **hotkey** | Replace on Ctrl+Shift+S | Available |
| **auto** | Auto-replace without confirmation | Off (dangerous) |

**Acceptance Criteria:**
- [ ] Popup appears near cursor position
- [ ] Popup auto-dismisses after 3 sec or on Esc
- [ ] Enter/Click confirms replacement
- [ ] Replacement: Backspace × N, then paste corrected text
- [ ] Hotkey works globally

---

#### F4: Application Exclusions
**Description:** Исключение приложений где замена не нужна.

**Acceptance Criteria:**
- [ ] Exclusion list in config
- [ ] Can add via Settings UI
- [ ] Default exclusions: VSCode, IntelliJ, Terminal, iTerm, cmd, PowerShell

---

#### F5: Settings UI (Fyne)
**Description:** Окно настроек.

**Screens:**
1. **General** — enable/disable, status, version
2. **Languages** — select language pairs
3. **Behavior** — mode, popup timeout, hotkey
4. **Exclusions** — excluded apps list
5. **About** — version, GitHub link, license

**Acceptance Criteria:**
- [ ] Opens from system tray menu
- [ ] Saves to config.yaml
- [ ] Changes apply without restart

---

#### F6: System Tray
**Description:** Иконка в системном трее.

**Menu:**
```
WTFKey v1.0.0
─────────────
✓ Enabled / ○ Disabled
Settings...
─────────────
Quit
```

**Acceptance Criteria:**
- [ ] Different icon for enabled/disabled
- [ ] Double-click opens Settings

---

### Config File

**Locations:**
| OS | Path |
|----|------|
| Windows | `%APPDATA%\WTFKey\config.yaml` |
| macOS | `~/Library/Application Support/WTFKey/config.yaml` |
| Linux | `~/.config/wtfkey/config.yaml` |

**Schema:**
```yaml
version: 1

enabled: true

languages:
  primary: "ru"
  secondary: "en"
  additional_pairs: []

behavior:
  mode: "popup"  # popup | hotkey | auto
  popup_timeout_ms: 3000
  hotkey: "Ctrl+Shift+S"

detection:
  min_word_length: 3
  use_dictionary: true

excluded_apps:
  - "Code.exe"
  - "idea64.exe"
  - "Terminal.app"
  - "iTerm.app"
  - "WindowsTerminal.exe"

ui:
  start_minimized: true
  show_notifications: true
```

---

### Build & Release

**File:** `desktop/.goreleaser.yaml`
```yaml
version: 2

project_name: wtfkey

builds:
  - main: .
    binary: wtfkey
    goos:
      - windows
      - darwin
      - linux
    goarch:
      - amd64
      - arm64
    ldflags:
      - -s -w
      - -X main.version={{.Version}}

archives:
  - format: zip
    name_template: "wtfkey_{{ .Os }}_{{ .Arch }}"

release:
  github:
    owner: johndolan615
    name: wtfkey
```

**Commands:**
```bash
cd desktop

# Dev
go run .

# Build
go build -o wtfkey

# Release
goreleaser release --clean
```

---

## Part 2: Landing Page (Rails 8)

**Location:** `site/`

### Tech Stack

| Component | Technology |
|-----------|------------|
| Framework | Rails 8.0 |
| Database | SQLite3 (production too) |
| Background | SolidQueue |
| Cache | SolidCache |
| Assets | Propshaft + Importmap |
| CSS | Tailwind CSS |
| JS | Stimulus |
| Deploy | Kamal 2 |
| Hosting | Hetzner VPS CX22 (~€4/month) |

---

### Features

#### L1: Hero Section
- Заголовок "WTFKey"
- Подзаголовок "Забыл переключить раскладку? Не проблема."
- Download buttons
- Animated GIF demo

#### L2: Download Buttons
- Auto-detect user OS (primary button)
- Dropdown for other platforms
- Links to GitHub Releases
- Increment download counter on click

#### L3: Download Counter
- Total downloads displayed
- Updates on page load
- Format: "1,234 downloads"

#### L4: Changelog
- Last 5 releases on homepage
- Full changelog at /changelog
- Markdown-based

#### L5: FAQ Section
- Accordion (Stimulus)
- Questions: Installation, adding languages, exclusions, security, config location

#### L6: GitHub Link
- Header + footer
- Shows stars count (cached 1 hour)

---

### Database Schema
```ruby
# downloads
create_table :downloads do |t|
  t.integer :platform, null: false  # enum: windows, macos, linux
  t.string :version, null: false
  t.string :ip_hash, limit: 16
  t.datetime :created_at, null: false
end

# releases
create_table :releases do |t|
  t.string :version, null: false, index: { unique: true }
  t.text :changelog_md, null: false
  t.datetime :released_at, null: false
  t.timestamps
end
```

---

### Routes
```ruby
# site/config/routes.rb
Rails.application.routes.draw do
  root "pages#home"
  
  post "download/:platform", to: "downloads#create", as: :download
  get "changelog", to: "releases#index"
  get "faq", to: "pages#faq"
end
```

---

### Deployment (Kamal)

**File:** `site/config/deploy.yml`
```yaml
service: wtfkey-site

image: johndolan615/wtfkey-site

servers:
  web:
    hosts:
      - YOUR_HETZNER_IP
    labels:
      traefik.http.routers.wtfkey.rule: Host(`wtfkey.com`)
      traefik.http.routers.wtfkey.tls.certresolver: letsencrypt

registry:
  username: johndolan615
  password:
    - KAMAL_REGISTRY_PASSWORD

env:
  secret:
    - RAILS_MASTER_KEY

volumes:
  - "wtfkey_storage:/rails/storage"

traefik:
  args:
    entryPoints.websecure.address: ":443"
    certificatesResolvers.letsencrypt.acme.email: "your@email.com"
    certificatesResolvers.letsencrypt.acme.storage: "/letsencrypt/acme.json"
    certificatesResolvers.letsencrypt.acme.httpchallenge: true
    certificatesResolvers.letsencrypt.acme.httpchallenge.entrypoint: web
```

**Commands:**
```bash
cd site

# Dev
bin/rails server

# Deploy
kamal setup    # first time
kamal deploy   # updates
kamal logs -f  # logs
kamal console  # rails console
```

---

## Development Phases

### Phase 1: MVP Desktop (2-3 weeks)
- [ ] Project setup, Go modules
- [ ] Config loading (YAML)
- [ ] Keyboard hooks (Windows first)
- [ ] Layout detection (RU↔EN)
- [ ] Text replacement (hotkey mode)
- [ ] System tray (basic)

### Phase 2: Desktop Polish (1-2 weeks)
- [ ] Fyne settings UI
- [ ] Popup mode
- [ ] App exclusions
- [ ] macOS/Linux ports

### Phase 3: Landing (1 week)
- [ ] Rails app setup
- [ ] Hero + download buttons
- [ ] Download counter
- [ ] Changelog page
- [ ] Kamal deployment

### Phase 4: Release (1 week)
- [ ] GoReleaser setup
- [ ] GitHub Actions CI/CD
- [ ] README, LICENSE
- [ ] First public release

---

## Success Metrics

| Metric | Target |
|--------|--------|
| Binary size | <15MB |
| Memory usage | <30MB |
| CPU idle | <1% |
| Input latency | <10ms |
| Detection accuracy | >95% |
| Landing load time | <2s |

---

## Hetzner Setup (Step by Step)

1. **Create VPS:** Hetzner Cloud → CX22 (2 vCPU, 4GB, €4/mo)
2. **Add SSH key:** Settings → SSH Keys → Add your public key
3. **Create server:** Ubuntu 24.04, select your SSH key
4. **Point domain:** DNS A record wtfkey.com → server IP
5. **Install Docker:**
```bash
   ssh root@YOUR_IP
   curl -fsSL https://get.docker.com | sh
```
6. **Deploy:**
```bash
   cd site
   kamal setup
```

---

## License

**PolyForm Noncommercial 1.0.0**

- ✅ View, fork, modify code
- ✅ Personal/noncommercial use
- ✅ Attribution required
- ❌ Commercial use prohibited
- ❌ Selling prohibited

Full text: https://polyformproject.org/licenses/noncommercial/1.0.0/
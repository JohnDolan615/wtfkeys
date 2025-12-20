import { Controller } from "@hotwired/stimulus"

// Connects to data-controller="platform-detector"
export default class extends Controller {
  static targets = ["mainButton", "mainText", "mainIcon", "windowsLink", "macosLink", "linuxLink"]

  connect() {
    this.detectPlatform()
  }

  detectPlatform() {
    const userAgent = navigator.userAgent.toLowerCase()
    const platform = navigator.platform.toLowerCase()

    let detectedOS = 'windows' // default
    let osName = 'Windows'
    let downloadPath = '/downloads/windows'

    // Detect macOS
    if (platform.includes('mac') || userAgent.includes('mac os')) {
      detectedOS = 'macos'
      osName = 'macOS'
      downloadPath = '/downloads/macos'
    }
    // Detect Linux
    else if (platform.includes('linux') || userAgent.includes('linux')) {
      detectedOS = 'linux'
      osName = 'Linux'
      downloadPath = '/downloads/linux'
    }

    // Update main button
    this.mainTextTarget.textContent = `Download for ${osName}`
    this.mainButtonTarget.setAttribute('formaction', downloadPath)

    // Update icon
    this.updateIcon(detectedOS)

    // Highlight current platform link
    this.highlightPlatformLink(detectedOS)
  }

  updateIcon(os) {
    const icons = {
      windows: '<path d="M0 3.449L9.75 2.1v9.451H0m10.949-9.602L24 0v11.4H10.949M0 12.6h9.75v9.451L0 20.699M10.949 12.6H24V24l-12.9-1.801"/>',
      macos: '<path d="M18.71 19.5c-.83 1.24-1.71 2.45-3.05 2.47-1.34.03-1.77-.79-3.29-.79-1.53 0-2 .77-3.27.82-1.31.05-2.3-1.32-3.14-2.53C4.25 17 2.94 12.45 4.7 9.39c.87-1.52 2.43-2.48 4.12-2.51 1.28-.02 2.5.87 3.29.87.78 0 2.26-1.07 3.81-.91.65.03 2.47.26 3.64 1.98-.09.06-2.17 1.28-2.15 3.81.03 3.02 2.65 4.03 2.68 4.04-.03.07-.42 1.44-1.38 2.83M13 3.5c.73-.83 1.94-1.46 2.94-1.5.13 1.17-.34 2.35-1.04 3.19-.69.85-1.83 1.51-2.95 1.42-.15-1.15.41-2.35 1.05-3.11z"/>',
      linux: '<path d="M12.504 0c-.155 0-.315.008-.48.021-4.226.333-3.105 4.807-3.17 6.298-.076 1.092-.3 1.953-1.05 3.02-.885 1.051-2.127 2.75-2.716 4.521-.278.84-.41 1.848-.127 2.791.79 2.34 2.916 3.825 5.283 3.825.363 0 .711-.038 1.058-.115-.148.405-.168.853-.168 1.299 0 1.273.213 2.58.798 3.74.292.579.68 1.1 1.084 1.582.445.53.915 1.04 1.408 1.529.987.978 2.013 1.902 3.07 2.771l.195-.195c-.012-.116-.012-.232-.012-.347 0-2.332 1.288-4.36 3.355-5.15.998-.383 2.07-.528 3.141-.458 1.07.07 2.142.354 3.127.81.49.227.98.512 1.47.854.49.342.98.74 1.47 1.195L24 17.88c-.012-.116-.012-.232-.012-.347 0-2.332 1.288-4.36 3.355-5.15.998-.383 2.07-.528 3.141-.458 1.07.07 2.142.354 3.127.81.49.227.98.512 1.47.854.49.342.98.74 1.47 1.195 0-2.332-1.288-4.36-3.355-5.15-.998-.383-2.07-.528-3.141-.458-1.07.07-2.142.354-3.127.81-.49.227-.98.512-1.47.854-.49.342-.98.74-1.47 1.195 0-2.332-1.288-4.36-3.355-5.15-.998-.383-2.07-.528-3.141-.458-1.07.07-2.142.354-3.127.81-.49.227-.98.512-1.47.854-.49.342-.98.74-1.47 1.195z"/>'
    }

    this.mainIconTarget.innerHTML = icons[os]
  }

  highlightPlatformLink(os) {
    // Reset all links
    this.windowsLinkTarget.classList.remove('text-white', 'font-semibold')
    this.macosLinkTarget.classList.remove('text-white', 'font-semibold')
    this.linuxLinkTarget.classList.remove('text-white', 'font-semibold')

    // Highlight current platform
    if (os === 'windows') {
      this.windowsLinkTarget.classList.add('text-white', 'font-semibold')
    } else if (os === 'macos') {
      this.macosLinkTarget.classList.add('text-white', 'font-semibold')
    } else if (os === 'linux') {
      this.linuxLinkTarget.classList.add('text-white', 'font-semibold')
    }
  }
}

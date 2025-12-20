import { Controller } from "@hotwired/stimulus"

// Typing demo animation for the Instant Detection feature card
// Simulates typing wrong text and transforming it to correct text
export default class extends Controller {
  static targets = ["wrongText", "correctText", "result"]
  static values = {
    wrong: { type: String, default: "ghbdtn" },
    correct: { type: String, default: "\u043f\u0440\u0438\u0432\u0435\u0442" },
    typingSpeed: { type: Number, default: 120 },
    pauseDuration: { type: Number, default: 1800 }
  }

  connect() {
    this.startAnimation()
  }

  disconnect() {
    this.stopAnimation()
  }

  startAnimation() {
    this.isRunning = true
    this.typeWrongText()
  }

  stopAnimation() {
    this.isRunning = false
    if (this.timeoutId) {
      clearTimeout(this.timeoutId)
    }
  }

  async typeWrongText() {
    if (!this.isRunning) return

    const text = this.wrongValue
    this.wrongTextTarget.textContent = ""
    this.wrongTextTarget.classList.remove("hidden", "opacity-0")
    this.correctTextTarget.classList.add("hidden")
    this.resultTarget.textContent = ""

    // Type each character with a delay
    for (let i = 0; i < text.length; i++) {
      if (!this.isRunning) return
      this.wrongTextTarget.textContent = text.substring(0, i + 1)
      await this.sleep(this.typingSpeedValue)
    }

    // Pause before transformation
    await this.sleep(this.pauseDurationValue)

    if (!this.isRunning) return
    this.transformText()
  }

  async transformText() {
    if (!this.isRunning) return

    // Flash effect - hide wrong text
    this.wrongTextTarget.classList.add("opacity-0")
    await this.sleep(200)

    // Show correct text with glow
    this.wrongTextTarget.classList.add("hidden")
    this.correctTextTarget.textContent = this.correctValue
    this.correctTextTarget.classList.remove("hidden", "opacity-0")
    this.resultTarget.textContent = this.correctValue

    // Hold the correct text
    await this.sleep(this.pauseDurationValue * 1.5)

    if (!this.isRunning) return
    this.resetAnimation()
  }

  async resetAnimation() {
    if (!this.isRunning) return

    // Fade out correct text
    this.correctTextTarget.classList.add("opacity-0")
    this.resultTarget.textContent = ""
    await this.sleep(300)

    // Reset state
    this.correctTextTarget.classList.add("hidden")
    this.wrongTextTarget.classList.remove("hidden", "opacity-0")
    this.wrongTextTarget.textContent = ""

    // Small pause before restarting
    await this.sleep(800)

    if (this.isRunning) {
      this.typeWrongText()
    }
  }

  sleep(ms) {
    return new Promise(resolve => {
      this.timeoutId = setTimeout(resolve, ms)
    })
  }
}

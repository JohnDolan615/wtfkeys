import { Controller } from "@hotwired/stimulus"

// Connects to data-controller="accordion"
export default class extends Controller {
  static targets = ["content", "icon"]

  connect() {
    // Close all items by default
    this.contentTargets.forEach(content => {
      content.classList.remove("expanded")
    })
  }

  toggle(event) {
    const button = event.currentTarget
    const faqItem = button.closest(".glass-card")
    const content = faqItem.querySelector("[data-accordion-target='content']")
    const icon = faqItem.querySelector("[data-accordion-target='icon']")

    const isExpanded = content.classList.contains("expanded")

    // Close all other items first (only one open at a time)
    this.closeAll()

    // Toggle current item
    if (!isExpanded) {
      content.classList.add("expanded")
      icon.style.transform = "rotate(180deg)"
    }
  }

  closeAll() {
    this.contentTargets.forEach(content => {
      content.classList.remove("expanded")
    })

    this.iconTargets.forEach(icon => {
      icon.style.transform = "rotate(0deg)"
    })
  }
}

# This file should ensure the existence of records required to run the application in every environment (production,
# development, test). The code here should be idempotent so that it can be executed at any point in every environment.
# The data can then be loaded with the bin/rails db:seed command (or created alongside the database with db:setup).
#
# Example:
#
#   ["Action", "Comedy", "Drama", "Horror"].each do |genre_name|
#     MovieGenre.find_or_create_by!(name: genre_name)
#   end

# Initial Release
Release.find_or_create_by!(version: "1.0.0") do |r|
  r.changelog_md = <<~MD
    ## 1.0.0 — Initial Release

    - Keyboard layout detection (RU ↔ EN)
    - Popup and hotkey replacement modes
    - Windows, macOS, Linux support
    - Application exclusions
    - System tray integration
  MD
  r.released_at = Time.current
end

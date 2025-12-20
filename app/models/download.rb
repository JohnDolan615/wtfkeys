class Download < ApplicationRecord
  enum :platform, { windows: 0, macos: 1, linux: 2 }

  validates :platform, presence: true
  validates :version, presence: true

  # Track a new download with hashed IP
  def self.track!(platform:, version:, request:)
    create!(
      platform: platform,
      version: version,
      ip_hash: hash_ip(request.remote_ip)
    )
  end

  # Get total download count with 5-minute caching
  def self.total_count
    Rails.cache.fetch("downloads:total_count", expires_in: 5.minutes) do
      count
    end
  end

  # Get downloads grouped by platform with 5-minute caching
  def self.by_platform
    Rails.cache.fetch("downloads:by_platform", expires_in: 5.minutes) do
      group(:platform).count
    end
  end

  private

  # Hash IP address for privacy (first 16 chars of SHA256)
  def self.hash_ip(ip)
    Digest::SHA256.hexdigest(ip.to_s)[0, 16]
  end
end

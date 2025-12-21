class DownloadsController < ApplicationController
  skip_before_action :verify_authenticity_token, only: [:create]

  GITHUB_BASE = "https://github.com/JohnDolan615/wtfkeys/releases/latest/download"

  PLATFORM_FILES = {
    "windows" => "wtfkey_windows_amd64.zip",
    "macos" => "wtfkey_darwin_amd64.zip",
    "linux" => "wtfkey_linux_amd64.zip"
  }.freeze

  def create
    platform = params[:platform]

    unless PLATFORM_FILES.key?(platform)
      redirect_to root_path, alert: "Unknown platform"
      return
    end

    Download.track!(
      platform: platform,
      version: Release.latest.first&.version || "1.0.0",
      request: request
    )

    redirect_to release_url(platform), allow_other_host: true
  end

  private

  def release_url(platform)
    "#{GITHUB_BASE}/#{PLATFORM_FILES[platform]}"
  end
end

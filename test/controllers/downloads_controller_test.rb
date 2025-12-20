require "test_helper"

class DownloadsControllerTest < ActionDispatch::IntegrationTest
  test "should track windows download and redirect to GitHub" do
    assert_difference "Download.count", 1 do
      post download_path("windows")
    end

    assert_redirected_to "https://github.com/JohnDolan615/wtfkeys/releases/latest/download/wtfkey_windows_amd64.zip"

    # Verify download record
    download = Download.last
    assert_equal "windows", download.platform
    assert_not_nil download.version
    assert_not_nil download.ip_hash
  end

  test "should track macos download and redirect to GitHub" do
    assert_difference "Download.count", 1 do
      post download_path("macos")
    end

    assert_redirected_to "https://github.com/JohnDolan615/wtfkeys/releases/latest/download/wtfkey_darwin_amd64.zip"

    # Verify download record
    download = Download.last
    assert_equal "macos", download.platform
  end

  test "should track linux download and redirect to GitHub" do
    assert_difference "Download.count", 1 do
      post download_path("linux")
    end

    assert_redirected_to "https://github.com/JohnDolan615/wtfkeys/releases/latest/download/wtfkey_linux_amd64.zip"

    # Verify download record
    download = Download.last
    assert_equal "linux", download.platform
  end

  test "should use latest release version when available" do
    release = Release.create!(
      version: "3.0.0",
      changelog_md: "Test release",
      released_at: Time.current
    )

    post download_path("windows")

    download = Download.last
    assert_equal "3.0.0", download.version
  end

  test "should use default version when no releases exist" do
    Release.delete_all

    post download_path("windows")

    download = Download.last
    assert_equal "1.0.0", download.version
  end

  test "should handle invalid platform with redirect and alert" do
    assert_no_difference "Download.count" do
      post download_path("invalid")
    end

    assert_redirected_to root_path
    assert_equal "Unknown platform", flash[:alert]
  end

  test "should hash IP address for privacy" do
    post download_path("windows")

    download = Download.last
    assert_not_nil download.ip_hash
    assert_equal 16, download.ip_hash.length # First 16 chars of SHA256
    refute_includes download.ip_hash, "." # Should not contain raw IP
  end

  test "should allow external redirect to GitHub" do
    post download_path("windows")

    # Verify redirect is allowed to external GitHub host
    assert_response :redirect
    assert_match %r{^https://github\.com/}, @response.location
  end

  test "download buttons on home page should use POST method" do
    get root_path

    # Rails generates forms with method="post" attribute
    assert_select "form[action='#{download_path('windows')}'][method='post']"
    assert_select "form[action='#{download_path('macos')}'][method='post']"
    assert_select "form[action='#{download_path('linux')}'][method='post']"
  end
end

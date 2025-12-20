require "test_helper"

class PagesControllerTest < ActionDispatch::IntegrationTest
  test "should get home" do
    get root_url
    assert_response :success
  end

  test "home page should display download count" do
    get root_url
    # Check that the download count is displayed (new design uses "Downloaded by ... developers worldwide")
    assert_select ".text-gray-500", text: /Downloaded by/i
  end

  test "home page should display latest releases" do
    get root_url

    # Should display release versions in the new badge format (v1.0.0, v2.0.0)
    assert_select ".glass-card span", text: /v1\.0\.0/
    assert_select ".glass-card span", text: /v2\.0\.0/
  end

  test "home page should display app name and tagline" do
    get root_url

    assert_select "h1 span", text: "WTFKey"
    # i18n: Default locale is English
    assert_select "p", text: /Forgot to switch your keyboard layout/
    assert_select "p", text: /Cross-platform keyboard layout/i
  end

  test "home page should display features section" do
    get root_url

    # New design feature titles
    assert_select "h3", text: "Cross-Platform"
    assert_select "h3", text: "Zero Telemetry"
    assert_select "h3", text: "Instant Detection"
  end

  test "home page should display download buttons" do
    get root_url

    # New design has "Download for Windows" as main button text
    assert_select "button", text: /Download for Windows/
    # Secondary buttons just show platform names
    assert_select "button span", text: "Windows"
    assert_select "button span", text: "macOS"
    assert_select "button span", text: "Linux"
  end

  test "home page should limit releases to 3" do
    # Clear existing releases from fixtures
    Release.delete_all

    # Create 5 releases
    5.times do |i|
      Release.create!(
        version: "3.#{i}.0",
        changelog_md: "## 3.#{i}.0\n\n- Test release",
        released_at: i.days.ago
      )
    end

    get root_url

    # New design shows 3 releases in the releases section
    # Use testid selector to target only the releases list
    assert_select "[data-testid='releases-list'] .glass-card", count: 3
  end

  test "should get faq" do
    get faq_url
    assert_response :success
  end

  test "faq page should display heading" do
    get faq_url
    assert_select "h1 span", text: "Frequently Asked Questions"
  end

  test "faq page should display categories" do
    get faq_url

    # New design organizes by category with h2 section headers
    assert_select "h2 span", text: "Installation"
    assert_select "h2 span", text: "Usage"
    assert_select "h2 span", text: "Configuration"
    assert_select "h2 span", text: "Security & Privacy"
  end

  test "faq page should link back to home" do
    get faq_url
    assert_select "a[href=?]", root_path, text: /Back to Home/
  end

  test "faq page should display installation questions" do
    get faq_url
    # Check for FAQ item questions in the Installation section
    assert_select "button", text: /How do I install WTFKey/
    assert_select "button", text: /What are the system requirements/
  end
end

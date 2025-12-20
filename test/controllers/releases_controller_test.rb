require "test_helper"

class ReleasesControllerTest < ActionDispatch::IntegrationTest
  test "should get index" do
    get changelog_url
    assert_response :success
  end

  test "index page should display page title" do
    get changelog_url
    assert_select "h1", text: "Changelog"
  end

  test "index page should display all releases" do
    get changelog_url

    # Should display both releases from fixtures
    assert_select "h2", text: "Version 1.0.0"
    assert_select "h2", text: "Version 2.0.0"
  end

  test "index page should display release dates" do
    get changelog_url

    # Check for time elements with datetime attribute
    assert_select "time[datetime]", minimum: 2
  end

  test "index page should display release changelogs" do
    get changelog_url

    # Releases should be in white cards with blue left border
    assert_select ".bg-white.rounded-lg.shadow-md.p-6.border-l-4.border-blue-600", count: 2
  end

  test "index page should display releases in descending order" do
    get changelog_url

    # Create a new release that should appear first
    Release.create!(
      version: "3.0.0",
      changelog_md: "## 3.0.0\n\n- Latest release",
      released_at: Time.current
    )

    get changelog_url

    # Get all release version headers in order
    response_body = @response.body
    version_1_index = response_body.index("Version 1.0.0")
    version_2_index = response_body.index("Version 2.0.0")
    version_3_index = response_body.index("Version 3.0.0")

    # Version 3.0.0 should appear before 2.0.0, which should appear before 1.0.0
    assert version_3_index < version_2_index
    assert version_2_index < version_1_index
  end

  test "index page should link back to home" do
    get changelog_url
    assert_select "a[href=?]", root_path, text: "Back to Home"
  end

  test "index page should show empty state when no releases" do
    # Delete all releases
    Release.delete_all

    get changelog_url

    # Should show empty state
    assert_select "h2", text: "No releases yet"
    assert_select "p", text: /Check back soon/i
  end

  test "empty state should not show release cards" do
    Release.delete_all

    get changelog_url

    # Should not have any release cards
    assert_select ".bg-white.rounded-lg.shadow-md.p-6.border-l-4.border-blue-600", count: 0
  end

  test "index page should render changelog HTML" do
    get changelog_url

    # The changelog_html method should convert markdown to HTML
    # Check that HTML elements from the markdown are present
    assert_select ".prose"
  end
end

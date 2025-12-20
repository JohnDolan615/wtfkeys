require "test_helper"

class ReleaseTest < ActiveSupport::TestCase
  setup do
    Release.delete_all
    Rails.cache.clear
    @release = Release.new(
      version: "1.0.0",
      changelog_md: "## 1.0.0\n\n- Initial release",
      released_at: Time.current
    )
  end

  test "valid release" do
    assert @release.valid?
  end

  # Validation tests
  test "requires version" do
    @release.version = nil
    assert_not @release.valid?
    assert_includes @release.errors[:version], "can't be blank"
  end

  test "requires changelog_md" do
    @release.changelog_md = nil
    assert_not @release.valid?
    assert_includes @release.errors[:changelog_md], "can't be blank"
  end

  test "requires released_at" do
    @release.released_at = nil
    assert_not @release.valid?
    assert_includes @release.errors[:released_at], "can't be blank"
  end

  test "requires unique version" do
    @release.save!
    duplicate = Release.new(
      version: "1.0.0",
      changelog_md: "Different changelog",
      released_at: Time.current
    )
    assert_not duplicate.valid?
    assert_includes duplicate.errors[:version], "has already been taken"
  end

  # Scope tests
  test "default scope orders by released_at descending" do
    old_release = Release.create!(
      version: "1.0.0",
      changelog_md: "Old",
      released_at: 2.days.ago
    )
    new_release = Release.create!(
      version: "2.0.0",
      changelog_md: "New",
      released_at: 1.day.ago
    )

    releases = Release.all
    assert_equal new_release.id, releases.first.id
    assert_equal old_release.id, releases.second.id
  end

  test "latest scope returns n most recent releases" do
    3.times do |i|
      Release.create!(
        version: "1.#{i}.0",
        changelog_md: "Release #{i}",
        released_at: i.days.ago
      )
    end

    assert_equal 1, Release.latest.count
    assert_equal 2, Release.latest(2).count
    assert_equal 3, Release.latest(3).count
  end

  # Method tests
  test "changelog_html converts markdown headers" do
    @release.changelog_md = "## Main Header\n\n### Sub Header"
    @release.save!

    html = @release.changelog_html
    assert_includes html, '<h2 class="text-xl font-bold mt-4 mb-2">Main Header</h2>'
    assert_includes html, '<h3 class="text-lg font-semibold mt-3 mb-2">Sub Header</h3>'
  end

  test "changelog_html converts markdown bold" do
    @release.changelog_md = "**bold text**"
    @release.save!

    html = @release.changelog_html
    assert_includes html, '<strong class="font-semibold">bold text</strong>'
  end

  test "changelog_html converts markdown italic" do
    @release.changelog_md = "*italic text*"
    @release.save!

    html = @release.changelog_html
    assert_includes html, '<em class="italic">italic text</em>'
  end

  test "changelog_html converts markdown lists" do
    @release.changelog_md = "- Item 1\n- Item 2"
    @release.save!

    html = @release.changelog_html
    assert_includes html, '<ul class="list-disc list-inside space-y-1 mb-4">'
    assert_includes html, '<li class="ml-4">Item 1</li>'
    assert_includes html, '<li class="ml-4">Item 2</li>'
  end

  test "changelog_html converts markdown links" do
    @release.changelog_md = "[GitHub](https://github.com)"
    @release.save!

    html = @release.changelog_html
    assert_includes html, '<a href="https://github.com" class="text-blue-600 hover:underline">GitHub</a>'
  end

  test "changelog_html converts markdown code" do
    @release.changelog_md = "`code block`"
    @release.save!

    html = @release.changelog_html
    assert_includes html, '<code class="bg-gray-100 px-1 py-0.5 rounded text-sm font-mono">code block</code>'
  end

  test "changelog_html returns consistent results" do
    @release.save!

    # Multiple calls should return consistent results
    html1 = @release.changelog_html
    html2 = @release.changelog_html
    assert_equal html1, html2

    # Verify content is correct
    assert_includes html1, "1.0.0"
    assert_includes html1, "Initial release"
  end

  test "changelog_html cache expires after update" do
    @release.save!

    html1 = @release.changelog_html

    # Update and save to change updated_at
    @release.update!(changelog_md: "## New Content")

    html2 = @release.changelog_html
    assert_not_equal html1, html2
    assert_includes html2, "New Content"
  end
end

require "application_system_test_case"

class LearnMoreLinksTest < ApplicationSystemTestCase
  test "Instant Detection Learn more link navigates to FAQ usage section" do
    visit root_path

    # Find the showcase card section (not the bento grid)
    # Use the first "Learn more" link which belongs to Instant Detection
    all("a", text: "Learn more").first.click

    # Verify we're on the FAQ page (Capybara strips hash fragments)
    assert_current_path "/faq"

    # Verify the Usage section is visible and we scrolled to it
    assert_selector "h2", text: /Usage/i
    assert_selector "#faq-usage"

    # Verify the page has the correct anchor in the URL (using JS)
    assert_equal "faq-usage", page.evaluate_script("window.location.hash.substring(1)")
  end

  test "Smart Correction Learn more link navigates to FAQ usage section" do
    visit root_path

    # Find the second "Learn more" link (Smart Correction)
    all("a", text: "Learn more")[1].click

    # Verify we're on the FAQ page
    assert_current_path "/faq"

    # Verify the Usage section is visible
    assert_selector "#faq-usage"

    # Verify the anchor is correct
    assert_equal "faq-usage", page.evaluate_script("window.location.hash.substring(1)")
  end

  test "Multi-Language Learn more link navigates to FAQ configuration section" do
    visit root_path

    # Find the third "Learn more" link (Multi-Language)
    all("a", text: "Learn more")[2].click

    # Verify we're on the FAQ page
    assert_current_path "/faq"

    # Verify the Configuration section is visible
    assert_selector "h2", text: /Configuration/i
    assert_selector "#faq-configuration"

    # Verify the anchor is correct
    assert_equal "faq-configuration", page.evaluate_script("window.location.hash.substring(1)")
  end

  test "Russian version Instant Detection link works with locale" do
    visit "/ru"

    # Find the first "Подробнее" (Learn more) link
    all("a", text: "Подробнее").first.click

    # Verify we're on the FAQ page with locale
    assert_match %r{/faq}, current_path

    # Verify Russian content is displayed and anchor is correct
    assert_selector "#faq-usage"
    assert_equal "faq-usage", page.evaluate_script("window.location.hash.substring(1)")
  end

  test "Russian version Multi-Language link works with locale" do
    visit "/ru"

    # Find the third "Подробнее" (Learn more) link (Multi-Language card)
    all("a", text: "Подробнее")[2].click

    # Verify we're on the FAQ page with locale
    assert_match %r{/faq}, current_path

    # Verify the Configuration section is visible
    assert_selector "#faq-configuration"
    assert_equal "faq-configuration", page.evaluate_script("window.location.hash.substring(1)")
  end

  test "anchor links are properly formed in HTML" do
    visit root_path

    # Verify all three "Learn more" links exist with correct hrefs
    assert_selector "a[href='/faq#faq-usage']", count: 2 # Instant Detection and Smart Correction
    assert_selector "a[href='/faq#faq-configuration']", count: 1 # Multi-Language
  end

  test "anchor scrolling positions the target section correctly" do
    visit root_path

    # Click the Multi-Language link to test scrolling
    all("a", text: "Learn more")[2].click

    # Wait for navigation and scroll
    sleep 0.5

    # Verify the #faq-configuration element is in the viewport
    # Get the element's position
    config_section = find("#faq-configuration")
    assert config_section.visible?

    # Get viewport scroll position
    scroll_y = page.evaluate_script("window.pageYOffset || document.documentElement.scrollTop")

    # The section should be near the top of the viewport (allowing for header)
    # We're not at the very top of the page (scroll_y should be > 0)
    assert scroll_y > 0, "Page should have scrolled to the anchor"
  end
end

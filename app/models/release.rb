class Release < ApplicationRecord
  # Validations
  validates :version, presence: true, uniqueness: true
  validates :changelog_md, presence: true
  validates :released_at, presence: true

  # Default scope - newest releases first
  default_scope { order(released_at: :desc) }

  # Scopes
  scope :latest, ->(n = 1) { limit(n) }

  # Public methods
  def changelog_html
    Rails.cache.fetch("release_html_#{id}_#{updated_at.to_i}", expires_in: 1.hour) do
      simple_markdown_to_html(changelog_md)
    end
  end

  private

  def simple_markdown_to_html(md)
    html = md.dup

    # Headers (## Header -> <h2>)
    html.gsub!(/^## (.+)$/, '<h2 class="text-xl font-bold mt-4 mb-2">\1</h2>')
    html.gsub!(/^### (.+)$/, '<h3 class="text-lg font-semibold mt-3 mb-2">\1</h3>')

    # Bold (**text** -> <strong>)
    html.gsub!(/\*\*(.+?)\*\*/, '<strong class="font-semibold">\1</strong>')

    # Italic (*text* -> <em>)
    html.gsub!(/\*(.+?)\*/, '<em class="italic">\1</em>')

    # Unordered lists (- item -> <li>)
    html.gsub!(/^- (.+)$/, '<li class="ml-4">\1</li>')
    html = html.gsub(/(<li class="ml-4">.*<\/li>\n?)+/) do |list|
      "<ul class=\"list-disc list-inside space-y-1 mb-4\">#{list}</ul>"
    end

    # Links ([text](url) -> <a>)
    html.gsub!(/\[(.+?)\]\((.+?)\)/, '<a href="\2" class="text-blue-600 hover:underline">\1</a>')

    # Code blocks (`code` -> <code>)
    html.gsub!(/`(.+?)`/, '<code class="bg-gray-100 px-1 py-0.5 rounded text-sm font-mono">\1</code>')

    # Paragraphs (blank line separated text)
    html.split(/\n\n+/).map do |para|
      if para.start_with?("<h2", "<h3", "<ul", "<ol")
        para
      else
        "<p class=\"mb-4\">#{para.strip}</p>"
      end
    end.join("\n")
  end
end

class PagesController < ApplicationController
  def home
    @download_count = Download.total_count
    @latest_releases = Release.latest(3)
  end

  def faq
    # FAQ content in view partial
  end
end

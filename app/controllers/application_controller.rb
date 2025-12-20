class ApplicationController < ActionController::Base
  # Only allow modern browsers supporting webp images, web push, badges, import maps, CSS nesting, and CSS :has.
  allow_browser versions: :modern

  # Changes to the importmap will invalidate the etag for HTML responses
  stale_when_importmap_changes

  # Internationalization
  before_action :set_locale

  private

  def set_locale
    I18n.locale = extract_locale || I18n.default_locale
  end

  def extract_locale
    # First check URL params
    return params[:locale] if params[:locale].present? && I18n.available_locales.include?(params[:locale].to_sym)

    # Then check Accept-Language header for Russian browsers (CIS auto-detection)
    return :ru if request.env["HTTP_ACCEPT_LANGUAGE"]&.start_with?("ru")

    nil
  end

  def default_url_options
    { locale: I18n.locale == I18n.default_locale ? nil : I18n.locale }
  end
end

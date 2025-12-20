module ApplicationHelper
  def flash_class(type)
    case type.to_sym
    when :notice, :success
      "bg-emerald-500/20 text-emerald-400 border border-emerald-500/30"
    when :alert, :error
      "bg-red-500/20 text-red-400 border border-red-500/30"
    when :warning
      "bg-yellow-500/20 text-yellow-400 border border-yellow-500/30"
    else
      "bg-blue-500/20 text-blue-400 border border-blue-500/30"
    end
  end
end

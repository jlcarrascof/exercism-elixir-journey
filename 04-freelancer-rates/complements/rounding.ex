defmodule Rounding do
  def format_bill(amount) do
    ceil(amount)
  end

  def format_days(days) do
    Float.floor(days, 1)
  end
end

defmodule Discount do
  def apply_fee_discount(base_fee, discount_percentage) do
    factor = (discount_percentage / 100)
    amount_discount = base_fee * factor
    base_fee - amount_discount
  end
end

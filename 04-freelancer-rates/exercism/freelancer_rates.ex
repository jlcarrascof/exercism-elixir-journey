defmodule FreelancerRates do
  def daily_rate(hourly_rate) do
    hourly_rate * 8.0
  end

  def apply_discount(before_discount, discount) do
    discount_amount = (before_discount * discount) / 100
    before_discount - discount_amount
  end

  def monthly_rate(hourly_rate, discount) do
    monthly_amount = daily_rate(hourly_rate) * 22
    ceil(apply_discount(monthly_amount, discount))
  end

  def days_in_budget(budget, hourly_rate, discount) do
    daily_rate_with_discount = apply_discount(daily_rate(hourly_rate), discount)
    Float.floor(budget / daily_rate_with_discount, 1)
  end
end

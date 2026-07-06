defmodule Salary do
  def weekly_income(hourly_payout) do
    hourly_payout * 40.0
  end

  def clean_average(total_budget, contractors) do
    trunc(total_budget / contractors)
  end
end

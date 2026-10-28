budget = 850
trip_cost = 620
has_passport = true
is_member = false
vacation_days = 5
min_days_required = 3
bonus_points = 120
min_bonus = 100

# TODO: within_budget = budget > trip_cost && (budget - trip_cost) >= 200; imprímelo
within_budget = budget > trip_cost && (budget - trip_cost) >= 200
puts within_budget

# TODO: enough_days = vacation_days >= min_days_required && vacation_days <= 7; imprímelo
enough_days = vacation_days >= min_days_required && vacation_days <= 7
puts enough_days

# TODO: eligible_for_discount = has_passport || is_member; imprímelo
eligible_for_discount = has_passport || is_member
puts eligible_for_discount

# TODO: bonus_qualifies = bonus_points >= min_bonus && bonus_points % 10 == 0; imprímelo
bonus_qualifies = bonus_points >= min_bonus && bonus_points % 10 == 0
puts bonus_qualifies

# TODO: all_clear = within_budget && enough_days && eligible_for_discount && bonus_qualifies; imprímelo
all_clear = within_budget && enough_days && eligible_for_discount && bonus_qualifies
puts all_clear

# TODO: not_ready = (vacation_days < min_days_required) || (budget < trip_cost); imprímelo
not_ready = (vacation_days < min_days_required) || (budget < trip_cost)
puts not_ready

SELECT *
FROM people
WHERE (age > 30 AND (status = 'seeking' OR status = 'retired'))
   OR (age < 50 AND (status = 'employed' OR status = 'unemployed'))
   OR (age >= 20 AND age <= 28);

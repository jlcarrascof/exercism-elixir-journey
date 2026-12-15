SELECT *
FROM objects
WHERE (colorful = TRUE AND is_fragile = FALSE)
   OR (in_stock = TRUE AND size <= 2);

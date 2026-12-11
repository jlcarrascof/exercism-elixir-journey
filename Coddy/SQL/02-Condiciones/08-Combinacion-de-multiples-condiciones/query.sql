SELECT name, color
FROM candies
-- Escribe tu código a continuación
WHERE (color = 'brown' AND price = 2)
   OR (color = 'mixed' AND weight < 40);

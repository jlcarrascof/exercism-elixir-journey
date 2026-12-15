SELECT * FROM people
WHERE (age > 30 AND status = 'retired') -- Añade la condición para el estado 'seeking'
   OR status = 'seeking';

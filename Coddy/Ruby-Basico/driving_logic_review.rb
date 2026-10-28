# Variables proporcionadas
age = 25
has_license = true
years_of_experience = 3
has_insurance = false
is_weekend = true

# TODO: Escribe tu código a continuación
# Evalúa cada expresión e imprime el resultado (true o false)

# 1. Comprueba si la edad está entre 18 y 65 (inclusive) usando &&
puts age >= 18 && age <= 65

# 2. Comprueba si la persona puede conducir
puts age >= 18 && has_license

# 3. Comprueba si la persona es un conductor experimentado
puts has_license && years_of_experience >= 2

# 4. Comprueba si la persona necesita un seguro
puts has_license && !has_insurance

# 5. Comprueba si es un buen día para practicar la conducción
puts is_weekend || years_of_experience < 1

# 6. Comprueba si la persona es un conductor de fin de semana cualificado
puts age >= 21 && has_license && (is_weekend || has_insurance)

# Variables are already defined for you
temperature = 22
is_sunny = true
has_umbrella = false
is_weekend = true
has_homework = false

# TODO: Escribe tu código abajo
# Usa los operadores && y || para evaluar las expresiones
# Imprime cada resultado en una línea separada

# 1. Comprueba si temperature > 20 Y is_sunny es true
puts temperature > 20 && is_sunny

# 2. Comprueba si is_sunny es true O has_umbrella es true
puts is_sunny || has_umbrella

# 3. Comprueba si is_weekend es true Y has_homework es false
puts is_weekend && !has_homework

# 4. Comprueba si temperature < 10 O temperature > 30
puts temperature < 10 || temperature > 30

# 5. Comprueba si is_weekend es true Y is_sunny es true Y temperature >= 20
puts is_weekend && is_sunny && temperature >= 20

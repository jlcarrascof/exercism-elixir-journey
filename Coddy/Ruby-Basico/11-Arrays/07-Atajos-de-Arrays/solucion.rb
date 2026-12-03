# Leer las palabras separadas por espacios
words_input = gets.chomp

# Leer el rango (dos enteros separados por coma)
range_input = gets.chomp

# 1. Crear un array a partir de words_input usando split
words = words_input.split(" ")

# 2. Crear un array %w con alpha, beta, gamma
short_words = %w[alpha beta gamma]

# 3. Crear un array %i con start, middle, end
symbols = %i[start middle end]

# 4. Analizar el rango y crear un array usando el operador splat (*)
range_parts = range_input.split(",").map(&:to_i)
range_array = [*range_parts[0]..range_parts[1]]

# Mostrar los elementos de cada array en líneas separadas con líneas en blanco entre los arrays
puts words
puts
puts short_words
puts
puts symbols
puts
puts range_array

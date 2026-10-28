# Leer entrada
birth_year = gets.chomp.to_i
current_year = gets.chomp.to_i

# TODO: Escribe tu código a continuación para calcular la edad
age = current_year - birth_year

# TODO: Muestra el resultado usando interpolación de cadenas
puts "You are #{age} years old"

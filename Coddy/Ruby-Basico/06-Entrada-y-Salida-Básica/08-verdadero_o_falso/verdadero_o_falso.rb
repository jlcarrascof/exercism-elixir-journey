# Leer entrada
number = gets.chomp.to_i
lower_bound = gets.chomp.to_i
upper_bound = gets.chomp.to_i

# TODO: Escribe tu código a continuación
# Comprueba si el número está dentro del rango (inclusive) usando el operador &&
result = number >= lower_bound && number <= upper_bound

# Imprimir el resultado
puts result

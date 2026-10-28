# Leer la cantidad de números
n = gets.to_i

# TODO: Escribe tu código a continuación
# Leer n números y encontrar el más grande

max = gets.to_i
for i in 1..(n - 1)
  num = gets.to_i
  max = num if num > max
end

# Mostrar el resultado
puts max

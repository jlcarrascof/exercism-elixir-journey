# Leer los enteros separados por comas
input = gets.chomp

# Dividir la entrada en un arreglo de enteros
numbers = input.split(",").map(&:to_i)

# Inicializar la variable sum
sum = 0

# TODO: Escribe tu código a continuación
# Usa el iterador each para:
# 1. Imprimir cada número multiplicado por 3
# 2. Sumar cada número a la variable sum
numbers.each do |num|
  puts num * 3
  sum += num
end

# Imprimir la suma final
puts "Sum: #{sum}"
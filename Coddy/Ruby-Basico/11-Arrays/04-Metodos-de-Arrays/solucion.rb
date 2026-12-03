# Lee los números enteros separados por comas
input = gets.chomp

# Divide la entrada en cada coma y convierte cada parte en un número entero
numbers = input.split(",").map(&:to_i)

# 1. Ordena el arreglo de menor a mayor e imprime cada elemento
puts numbers.sort

# 2. Imprime una línea en blanco
puts

# 3. Ordena el arreglo de mayor a menor e imprime cada elemento
puts numbers.sort.reverse

# 4. Imprime una línea en blanco
puts

# 5. Imprime el valor mínimo
puts numbers.min

# 6. Imprime el valor máximo
puts numbers.max

# 7. Imprime la suma de todos los elementos
puts numbers.sum

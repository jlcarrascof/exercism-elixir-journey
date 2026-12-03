# Leer la entrada separada por comas
input = gets.chomp

# Dividir la entrada en un arreglo de enteros
numbers = input.split(",").map(&:to_i)

# Inicializar la variable del producto
product = 1

# Calcular el producto de todos los elementos
numbers.each do |n|
  product *= n
end

# Mostrar el resultado
puts product

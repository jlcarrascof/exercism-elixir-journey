# Leer los enteros separados por comas
input = gets.chomp
numbers = input.split(",").map(&:to_i)

# Crear un nuevo arreglo iterando a través del arreglo original
# desde el último elemento hasta el primero (NO uses el método reverse)
reversed_array = []
i = numbers.length - 1
while i >= 0
  reversed_array << numbers[i]
  i -= 1
end

# Imprimir cada elemento del arreglo invertido en su propia línea
reversed_array.each do |num|
  puts num
end

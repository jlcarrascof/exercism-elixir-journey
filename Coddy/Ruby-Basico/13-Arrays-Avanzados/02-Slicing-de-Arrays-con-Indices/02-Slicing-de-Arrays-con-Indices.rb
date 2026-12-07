# Lee las entradas
input_line = gets.chomp
start_index = gets.chomp.to_i
count = gets.chomp.to_i

# Divide la entrada en un arreglo
arr = input_line.split(",").map(&:strip)

# Extrae e imprime los elementos seleccionados
arr[start_index, count].each do |item|
  puts item
end

# Lee los valores separados por comas
input_values = gets.chomp

# Lee la especificación del rango
range_spec = gets.chomp

# Divide la entrada en un arreglo
values = input_values.split(",").map(&:strip)

# Analiza los índices y si el límite final es exclusivo
match = range_spec.match(/\A(-?\d+)(\.{2,3})(-?\d+)\z/)
start_index = match[1].to_i
separator = match[2]
end_index = match[3].to_i
range = Range.new(start_index, end_index, separator == "...")

# Imprime cada elemento de la porción seleccionada
values[range].each do |value|
  puts value
end

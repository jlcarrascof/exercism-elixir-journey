# Leer la entrada separada por comas
input = gets.chomp

# Dividir la entrada en un array
items = input.split(",")

# TODO: Usar each_with_index para imprimir cada ítem como una lista numerada
# Recuerda: el índice comienza en 0, pero necesitas mostrar empezando desde 1
# Formato: "Item 1: apple"
items.each_with_index do |item, index|
  puts "Item #{index + 1}: #{item}"
end
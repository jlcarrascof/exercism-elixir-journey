# Lee el inventario de la tienda (artículos separados por comas)
store_items = gets.chomp.split(",")

# Lee la lista de compras (artículos separados por comas)
shopping_list = gets.chomp.split(",")

# TODO: Escribe tu código a continuación
# Para cada artículo de la lista de compras, comprueba si está disponible en la tienda
# usando el método include? e imprime el resultado
shopping_list.each do |item|
  availability = store_items.include?(item) ? "Available" : "Not available"
  puts "#{item} - #{availability}"
end

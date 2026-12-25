# Leer entrada
product_name = gets.chomp
price = gets.chomp.to_f
quantity = gets.chomp.to_i
key_to_lookup = gets.chomp

# TODO: Escribe tu código debajo
# Crea un hash llamado 'product' con las claves "name", "price" y "stock"
# Luego usa el método fetch para recuperar el valor de key_to_lookup
# Usa el texto exacto de las instrucciones como valor predeterminado si la clave no existe
product = {
    "name" => product_name,
    "price" => price,
    "stock" => quantity
}
result = product.fetch(key_to_lookup, "Not found")

# Mostrar el resultado
puts result

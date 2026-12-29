# Leer la entrada
product_name = gets.chomp
initial_price = gets.chomp.to_f
new_price = gets.chomp.to_f
quantity = gets.chomp.to_i

# TODO: Escribe tu código a continuación
# 1. Crea un hash llamado 'product' con las claves "name" y "price"
product = {
    "name" => product_name,
    "price" => initial_price
}
# 2. Imprime el nombre del producto accediendo a la clave "name"
puts product["name"]
# 3. Actualiza la clave "price" con el nuevo precio
product["price"] = new_price
# 4. Añade una nueva clave "quantity" con el valor de la cantidad
product["quantity"] = quantity
# 5. Comprueba si la clave "quantity" existe e imprime el resultado
puts product.key?("quantity")
# 6. Imprime el número total de pares clave-valor
puts product.size
# 7. Imprime el hash final
puts product

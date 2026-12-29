# Lee la entrada
brand = gets.chomp
model = gets.chomp
year = gets.chomp.to_i

# TODO: Escribe tu código a continuación
# 1. Crea un hash llamado 'car' usando la sintaxis abreviada de símbolos con las claves :brand, :model y :year
car = {
    brand: brand,
    model: model,
    year: year
}
# 2. Imprime el valor de la clave :model
puts car[:model]
# 3. Añade una nueva clave :color con el valor "black"
car[:color] = "black"
# 4. Actualiza la clave :year sumando 1 a su valor actual
car[:year] += 1
# 5. Imprime el hash final
puts car

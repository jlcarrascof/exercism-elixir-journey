# Lee la entrada
title = gets.chomp
author = gets.chomp
year = gets.to_i

# TODO: Crea un hash llamado 'book' con tres pares clave-valor usando la sintaxis hash rocket (=>)
# Las claves deben ser: "title", "author", "year"
book = {
    "title" => title,
    "author" => author,
    "year" => year
}

# Muestra el hash
puts book

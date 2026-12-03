# Lee la entrada
str = gets.chomp

# TODO: Escribe tu código a continuación
# Usa each_char.with_index para recorrer la cadena
# Imprime cada carácter con su posición en el formato: Posición X: char
str.each_char.with_index do |char, index|
  puts "Position #{index}: #{char}"
end

# Imprime el número total de caracteres en el formato: Total characters: X
puts "Total characters: #{str.length}"
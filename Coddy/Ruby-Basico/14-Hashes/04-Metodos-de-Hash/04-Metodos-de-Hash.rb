# Lee la entrada
input_string = gets.chomp
key_to_check = gets.chomp

# Analiza la cadena de entrada para crear un hash
hash = {}
input_string.split(',').each do |pair|
  key, value = pair.split(':')
  hash[key] = value
end

# TODO: Escribe tu código a continuación
# Usa los métodos de hash para:
# 1. Imprimir cada clave (una por línea)
hash.keys.each { |key| puts key }
# 2. Imprimir "---" como separador
puts '---'
# 3. Imprimir cada valor (uno por línea)
hash.values.each { |value| puts value }
# 4. Imprimir "---" como separador
puts '---'
# 5. Imprimir el número de pares clave-valor
puts hash.size
# 6. Imprimir "---" como separador
puts '---'
# 7. Imprimir true/false si hash está vacío
puts hash.empty?
# 8. Imprimir "---" como separador
puts '---'
# 9. Imprime true/false según si key_to_check existe en hash
puts hash.key?(key_to_check)

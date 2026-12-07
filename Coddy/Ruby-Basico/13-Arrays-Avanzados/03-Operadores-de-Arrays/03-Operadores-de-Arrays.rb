# Lee los arreglos de entrada
input1 = gets.chomp.split(',').map(&:to_i)
input2 = gets.chomp.split(',').map(&:to_i)

# TODO: Escribe tu código a continuación
# Realiza las siguientes operaciones:
# 1. Concatenación usando +
puts input1 + input2
puts "---"
# 2. Diferencia usando -
puts input1 - input2
puts "---"
# 3. Intersección usando &
puts input1 & input2
puts "---"
# 4. Unión usando |
# Imprime cada resultado con "---" como separador entre operaciones
puts input1 | input2

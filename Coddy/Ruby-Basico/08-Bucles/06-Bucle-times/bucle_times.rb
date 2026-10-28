# Lee el número de iteraciones
n = gets.to_i

# TODO: Escribe tu código debajo
# Usa el bucle times con su índice para imprimir la tabla de multiplicar del 2
# Formato: 2 x [index] = [result]

n.times do |i|
  puts "2 x #{i} = #{2 * i}"
end

# Leer entrada
start = gets.chomp.to_i
end_num = gets.chomp.to_i

# TODO: Escribe tu código a continuación
# Iterar a través de los números desde start hasta end_num
# Usar next para omitir los números divisibles por 3
# Imprimir los números que NO son divisibles por 3

for i in start..end_num
  next if i % 3 == 0
  puts i
end

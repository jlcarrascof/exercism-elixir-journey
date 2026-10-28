# Leer la entrada
limit = gets.to_i
target = gets.to_i

# TODO: Escribe tu código debajo
# Recorre los números del 1 al limit
# Imprime cada número en su propia línea
# Cuando llegues al target, imprime el texto exacto de las instrucciones y sal del bucle

for i in 1..limit
  if i == target
    puts "Found!"
    break
  else
    puts i
  end
end

# Leer la entrada
n = gets.to_i

# TODO: Escribe tu código a continuación para calcular el factorial de n

factorial = 1
for i in 1..n
  factorial *= i
end

# Imprimir el resultado
puts factorial

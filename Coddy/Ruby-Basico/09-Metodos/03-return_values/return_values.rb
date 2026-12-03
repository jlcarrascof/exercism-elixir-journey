# Leer dos números enteros de la entrada
num1 = gets.chomp.to_i
num2 = gets.chomp.to_i

# TODO: Definir el método square a continuación
def square(n)
  n * n
end

# TODO: Calcular la suma de los cuadrados usando el método square e imprimir el resultado
puts square(num1) + square(num2)

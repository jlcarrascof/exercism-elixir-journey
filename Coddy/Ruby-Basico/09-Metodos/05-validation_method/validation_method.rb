# Leer entrada
number = gets.chomp.to_i
min = gets.chomp.to_i
max = gets.chomp.to_i

# TODO: Definir el método in_range? a continuación
def in_range?(number, min, max)
  number.between?(min, max)
end

# Llamar al método e imprimir el resultado
puts in_range?(number, min, max)

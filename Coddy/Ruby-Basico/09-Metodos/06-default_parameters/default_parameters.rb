# Leer entrada
a = gets.chomp.to_i
b_input = gets.chomp

# TODO: Define el método multiply con el parámetro b teniendo un valor por defecto de 1
def multiply(a, b = 1)
  a * b
end

# TODO: Llama al método apropiadamente basándote en si b_input es "none" o un número
# Si b_input es "none", llama a multiply solo con a
# Si b_input es un número, llama a multiply con a y b
if b_input == "none"
  result = multiply(a)
else
  result = multiply(a, b_input.to_i)
end

# Imprime el resultado
puts result

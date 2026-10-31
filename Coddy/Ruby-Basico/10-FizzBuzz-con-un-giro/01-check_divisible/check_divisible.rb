# Leer la entrada
number = gets.chomp.to_i
divisor = gets.chomp.to_i

# TODO: Crear un método llamado check_divisible que reciba dos argumentos:
# number y divisor. Devolver true si number es divisible por divisor, de lo contrario false.
def check_divisible(number, divisor)
  number % divisor == 0
end

# Llamar a tu método e imprimir el resultado
puts check_divisible(number, divisor)

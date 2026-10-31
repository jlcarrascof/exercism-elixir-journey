# Leer la entrada
n = gets.chomp.to_i

# TODO: Crear un método llamado check_divisible que reciba dos argumentos:
# number y divisor. Devolver true si number es divisible por divisor, de lo contrario false.
def check_divisible(number, divisor)
  number % divisor == 0
end

# TODO: Crear un método llamado fizzbuzz que reciba un argumento n.
# Devolver "FizzBuzz" si n es divisible por 3 y 5, "Fizz" si es divisible solo por 3,
# "Buzz" si es divisible solo por 5, o el número como cadena si nada aplica.
def fizzbuzz(n)
  if check_divisible(n, 3) && check_divisible(n, 5)
    "FizzBuzz"
  elsif check_divisible(n, 3)
    "Fizz"
  elsif check_divisible(n, 5)
    "Buzz"
  else
    n.to_s
  end
end

# TODO: Usar un bucle para iterar desde 1 hasta n
# Para cada número, llamar a fizzbuzz e imprimir el resultado
(1..n).each do |i|
  puts fizzbuzz(i)
end

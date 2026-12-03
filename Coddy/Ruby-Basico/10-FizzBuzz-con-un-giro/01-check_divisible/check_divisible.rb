# Leer la entrada
n = gets.chomp.to_i
fizz_divisor = gets.chomp.to_i
buzz_divisor = gets.chomp.to_i

# TODO: Crear un método llamado check_divisible que reciba dos argumentos:
# number y divisor. Devolver true si number es divisible por divisor, de lo contrario false.
def check_divisible(number, divisor)
  number % divisor == 0
end

# TODO: Crear un método llamado fizzbuzz que reciba tres argumentos:
# n (obligatorio), fizz_divisor (opcional, predeterminado 3), buzz_divisor (opcional, predeterminado 5)
# Devolver "FizzBuzz" si n es divisible por fizz_divisor y buzz_divisor,
# "Fizz" si es divisible solo por fizz_divisor,
# "Buzz" si es divisible solo por buzz_divisor,
# o el número como cadena si nada aplica.
def fizzbuzz(n, fizz_divisor = 3, buzz_divisor = 5)
  if check_divisible(n, fizz_divisor) && check_divisible(n, buzz_divisor)
    "FizzBuzz"
  elsif check_divisible(n, fizz_divisor)
    "Fizz"
  elsif check_divisible(n, buzz_divisor)
    "Buzz"
  else
    n.to_s
  end
end

# TODO: Usar un bucle para iterar desde 1 hasta n
# Para cada número, llamar a fizzbuzz con los tres argumentos e imprimir el resultado
(1..n).each do |i|
  puts fizzbuzz(i, fizz_divisor, buzz_divisor)
end

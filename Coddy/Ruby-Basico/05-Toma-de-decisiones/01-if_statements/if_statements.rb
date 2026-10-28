# Las variables ya están definidas para ti
score = 85
temperature = 30
is_member = true
balance = 150
age = 21

# TODO: Escribe tu código debajo
# Usa sentencias if para comprobar cada condición e imprimir el mensaje apropiado
if score >= 70
  puts "Passed!"
end

if temperature > 25 && is_member
  puts "Pool access granted"
end

if balance > 100 || is_member
  puts "Eligible for discount"
end

if age >= 21 && balance > 0
  puts "Can make purchase"
end

# Las variables ya están definidas para ti
temperature = 35
has_umbrella = false
account_balance = 50
withdrawal_amount = 75
player_score = 100
high_score = 100

# TODO: Escribe tu código a continuación
# Usa sentencias if-else para evaluar cada escenario e imprimir el mensaje apropiado
if temperature > 30
  puts "It's hot outside"
else
  puts "The weather is nice"
end

if has_umbrella
  puts "You're prepared for rain"
else
  puts "You might get wet"
end

if account_balance >= withdrawal_amount
  puts "Withdrawal approved"
else
  puts "Insufficient funds"
end

if player_score > high_score
  puts "New high score!"
else
  puts "Try again"
end

if temperature < 0 || temperature > 40
  puts "Extreme weather"
else
  puts "Normal conditions"
end

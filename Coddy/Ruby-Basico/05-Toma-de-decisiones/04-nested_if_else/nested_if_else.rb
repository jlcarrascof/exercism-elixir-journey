temperature = 15

# TODO: Escribe tu código debajo para clasificar la temperatura
# Usa if, elsif y else para imprimir el mensaje de aviso meteorológico apropiado
if temperature >= 30
  puts "Hot - Stay hydrated"
elsif temperature >= 20
  puts "Warm - Enjoy the day"
elsif temperature >= 10
  puts "Cool - Bring a jacket"
elsif temperature >= 0
  puts "Cold - Bundle up"
else
  puts "Freezing - Stay indoors"
end

# Las variables ya están definidas para ti
has_ticket = false
is_vip = true
items_in_cart = 0
battery_level = 15
is_charging = false

# TODO: Escribe tu código a continuación
# Usa sentencias unless para verificar cada condición e imprimir el mensaje apropiado
unless has_ticket
  puts "Please purchase a ticket"
end

unless is_vip
  puts "VIP access required"
end

unless items_in_cart > 0
  puts "Your cart is empty"
end

unless battery_level > 20
  puts "Low battery warning"
end

unless is_charging || battery_level > 50
  puts "Please charge your device"
end

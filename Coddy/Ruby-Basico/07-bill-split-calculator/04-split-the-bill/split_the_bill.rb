# TODO: Escribe tu código a continuación
# Usa puts para mostrar el mensaje de bienvenida
# Recuerda usar \n para nuevas líneas
puts "Welcome to the Bill Split Calculator!\nLet's split your bill fairly."

# Leer datos del usuario
bill = gets.chomp.to_f
tip_percent = gets.chomp.to_f
people = gets.chomp.to_f

# Mostrar confirmación
puts "Bill: $%g" % bill
puts "Tip: %g%%" % tip_percent
puts "People: %g" % people

# Calcular propina y total
tip_amount = bill * (tip_percent / 100)
total = bill + tip_amount

# Mostrar resultados
puts "Tip amount: $%g" % tip_amount
puts "Total with tip: $%g" % total

# Dividir la cuenta
per_person = total / people
puts "Each person pays: $%g" % per_person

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

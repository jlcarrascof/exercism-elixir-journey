# Lee la entrada
rows = gets.to_i
cols = gets.to_i

# TODO: Escribe tu código a continuación
# Usa bucles anidados para imprimir un rectángulo de asteriscos
# Usa print para los asteriscos de cada fila y puts para pasar a la siguiente línea

for row in 1..rows
  for col in 1..cols
    if col == cols
      print "*"
    else
      print "* "
    end
  end
  puts
end

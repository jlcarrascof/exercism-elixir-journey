# Arreglo de planetas
planets = ["Mercury", "Venus", "Earth", "Mars", "Jupiter", "Saturn", "Uranus", "Neptune"]

# Lee el índice de la entrada
index = gets.chomp.to_i

# 1. Accede al elemento en el índice dado e imprímelo
puts planets[index]

# 2. Imprime el primer elemento usando el método first
puts planets.first

# 3. Imprime el último elemento usando el método last
puts planets.last

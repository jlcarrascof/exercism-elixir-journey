# Leer la entrada para los tres partidos
match1 = eval(input())
match2 = eval(input())
match3 = eval(input())

# 1. Encontrar jugadores que participaron en los tres partidos
all_matches = match1 & match2 & match3

# 2. Encontrar jugadores que participaron en exactamente dos partidos
exactly_two = (match1 & match2 - match3) | (match1 & match3 - match2) | (match2 & match3 - match1)

# 3. Encontrar jugadores que participaron en un solo partido
only_one = (match1 - (match2 | match3)) | (match2 - (match1 | match3)) | (match3 - (match1 | match2))

# 4. Contar el total de jugadores únicos
total_unique = len(match1 | match2 | match3)

# 5. Encontrar jugadores solo en el Partido 1
match1_only = match1 - (match2 | match3)

# Imprimir los resultados en el formato especificado
print("Players in all matches:", sorted(list(all_matches)))
print("Players in exactly two matches:", sorted(list(exactly_two)))
print("Players in only one match:", sorted(list(only_one)))
print("Total unique players:", total_unique)
print("Players in Match 1 only:", sorted(list(match1_only)))

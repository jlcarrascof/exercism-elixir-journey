# Leer el código del proyecto
project_code = input()

# TODO: Verificar si project_code es un identificador válido
# Identificador válido: comienza con letra o guión bajo, contiene solo letras, dígitos, guiones bajos
# Imprimir "Valid" o "Invalid"
if project_code.isidentifier():
    print("Valid")
else:
    print("Invalid")

# Leer la primera lista de tipos de baldosas (separadas por espacios)
tiles_list1 = input().split()

# Leer la segunda lista de tipos de baldosas (separadas por espacios)
tiles_list2 = input().split()

# TODO: Encontrar todas las baldosas únicas de ambas listas y ordenarlas
# Pista: Puedes usar conjuntos para encontrar elementos únicos
unique_tiles = sorted(set(tiles_list1) | set(tiles_list2))

# Imprimir las baldosas únicas en orden ordenado (una por línea)
for tile in unique_tiles:
    print(tile)

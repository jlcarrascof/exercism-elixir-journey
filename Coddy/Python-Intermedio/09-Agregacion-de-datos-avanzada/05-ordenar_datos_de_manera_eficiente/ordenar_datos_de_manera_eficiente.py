# Entradas iniciales
numbers = [5, 3, 8, 1, 2]
words = ["elephant", "cat", "dolphin", "bee"]

# Tarea 1: Ordena los números en orden ascendente
# Tarea 2: Ordena los números en orden descendente
# Tarea 3: Ordena las palabras alfabéticamente
# Tarea 4: Ordena las palabras por longitud

# Reemplaza 'None' con tu código para cada tarea
ascending_numbers = sorted(numbers)
descending_numbers = sorted(numbers, reverse=True)
alphabetical_words = sorted(words)
length_sorted_words = sorted(words, key=len)

# Imprime los resultados
print("Ascending:", ascending_numbers)
print("Descending:", descending_numbers)
print("Alphabetical:", alphabetical_words)
print("By Length:", length_sorted_words)

def find_occurrences(text, pattern):
    # Escribe tu código aquí
    positions = []
    pattern_length = len(pattern)

    for i in range(len(text) - pattern_length + 1):
        if text[i:i + pattern_length] == pattern:
            positions.append(i)

    found = len(positions) > 0
    count = len(positions)

    return (found, count, positions)

# Leer entrada
text = input()
pattern = input()

# Llama a tu función e imprime el resultado
result = find_occurrences(text, pattern)
print(result)

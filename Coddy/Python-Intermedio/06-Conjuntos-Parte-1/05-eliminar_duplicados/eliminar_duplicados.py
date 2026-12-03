def remove_duplicates(numbers):
    # Escribe el código aquí
    seen = set()
    result = []
    for num in numbers:
        if num not in seen:
            seen.add(num)
            result.append(num)
    return result

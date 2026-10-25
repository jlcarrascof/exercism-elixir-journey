def filter_and_square_set(input_set):
    # Escribe código aquí
    return {x ** 2 for x in input_set if x % 2 != 0}

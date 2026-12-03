def sum_digits(n):
    # Escribe el código aquí
    if n < 10:
        return n
    return (n % 10) + sum_digits(n // 10)

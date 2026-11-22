# Lee un número de la entrada
number = int(input())

# Define tu función lambda aquí
categorize_number = lambda n: "Positive" if n > 0 else ("Zero" if n == 0 else "Negative")

# Llama a tu función lambda con el número de entrada e imprime el resultado
print(categorize_number(number))

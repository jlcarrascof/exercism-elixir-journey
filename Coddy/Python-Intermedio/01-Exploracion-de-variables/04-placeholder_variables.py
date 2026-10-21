# Bucle 5 veces usando una variable de marcador de posición
for _ in range(5):
    print("Iteration")
    
# Lista de números
numbers = [10, 20, 30, 40, 50]

# Desempaquetar la lista usando variables de marcador de posición
first, _, middle, _, last = numbers

# Imprimir los valores de first, middle y last
print(f"First: {first}")
print(f"Middle: {middle}")
print(f"Last: {last}")

# Escribe el código aquí
recipe_book = {
    "Pancakes": ["flour", "milk", "eggs", "sugar"],
    "Salad": ["lettuce", "tomato", "cucumber", "olive oil"]
}

# Imprimir ingredientes de Pancakes
print(recipe_book["Pancakes"])

# Añadir nueva receta Smoothie
recipe_book["Smoothie"] = ["banana", "milk", "honey"]

# Añadir blueberries a Smoothie
recipe_book["Smoothie"].append("blueberries")

# Imprimir el diccionario completo
print(recipe_book)

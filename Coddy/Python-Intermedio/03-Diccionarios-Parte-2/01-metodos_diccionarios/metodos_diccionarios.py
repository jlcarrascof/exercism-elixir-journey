# Paso 1: Crear el diccionario de calificaciones
grades = {
    "Alice": 85,
    "Bob": 90,
    "Charlie": 78
}

# Paso 2: Acceder a todas las claves y valores
print("Students:", grades.keys())
print("Grades:", grades.values())

# Paso 3: Agregar un nuevo estudiante
grades["Diana"] = 92

# Paso 4: Recuperar la calificación de un estudiante
bobs_grade = grades.get("Bob")
print("Bob's grade:", bobs_grade)

# Paso 5: Eliminar a un estudiante
grades.pop("Charlie")
print("Updated grades:", grades)

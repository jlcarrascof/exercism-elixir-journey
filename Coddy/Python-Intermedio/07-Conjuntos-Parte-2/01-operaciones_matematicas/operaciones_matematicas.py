def set_operations(set1, set2):
    # Reemplaza cada conjunto vacío a continuación con la operación de conjuntos correcta
    # Calcula la unión
    union_result = set1 | set2

    # Calculate the intersection
    intersection_result = set1 & set2

    # Calcula la diferencia
    difference_result = set1 - set2

    # Calculate the symmetric difference
    symmetric_difference_result = set1 ^ set2

    # Devuelve un diccionario que contiene los resultados
    return {
        "union": union_result,
        "intersection": intersection_result,
        "difference": difference_result,
        "symmetric_difference": symmetric_difference_result
    }

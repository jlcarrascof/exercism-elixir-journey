def sum_nested(nested_list):
    total = 0
    for element in nested_list:
        if isinstance(element, list):  # Comprobar si el elemento es una lista
            # TODO: Llamar recursivamente a sum_nested en la sublista y añadir al total
            total += sum_nested(element)
        else:
            # TODO: Añadir el entero directamente al total
            total += element
    return total

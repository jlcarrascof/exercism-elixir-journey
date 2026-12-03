def elements_of_freedom(elements):
    # Paso 1: Filtrar elementos con longitud >= 5
    filtered = [e.upper() for e in elements if len(e) >= 5]
    
    # Paso 2, 3 y 4: Eliminar duplicados preservando el orden y devolver resultado
    return list(dict.fromkeys(filtered))

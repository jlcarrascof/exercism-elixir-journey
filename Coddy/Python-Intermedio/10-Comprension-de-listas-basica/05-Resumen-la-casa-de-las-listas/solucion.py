def house_of_lists(list_of_lists):
    # Escribe el código aquí
    filtered = [lst for lst in list_of_lists if sum(lst) <= 50]
    combined = [n for lst in filtered for n in lst if n < 5]
    return combined

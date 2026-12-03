def dictionary_sorter(data_dict):
    # Usa sorted() para ordenar los elementos del diccionario por sus valores
    # Pista: data_dict.items() devuelve pares (key, value)
    # Pista: Usa el parámetro 'key' de sorted() para ordenar por valor

    # Escribe el código aquí
    sorted_items = sorted(data_dict.items(), key=lambda x: x[1])
    return dict(sorted_items)

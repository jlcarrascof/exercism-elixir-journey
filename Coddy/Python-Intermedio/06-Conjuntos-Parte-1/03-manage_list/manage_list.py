def manage_list(list1, element_to_append, index_to_remove):
    # Escribe el código aquí
    list1.append(element_to_append)
    
    try:
        del list1[index_to_remove]
    except IndexError:
        pass
    
    if len(list1) > 3:
        return "The list has more than 3 elements"
    else:
        return "The list has 3 or fewer elements"

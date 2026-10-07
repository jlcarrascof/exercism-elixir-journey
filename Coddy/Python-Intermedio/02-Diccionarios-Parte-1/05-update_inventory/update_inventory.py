def update_inventory(inventory_dict, item, quantity):
    # Escribe el código aquí
    if item in inventory_dict:
        inventory_dict[item] += quantity
    else:
        inventory_dict[item] = quantity
    return inventory_dict

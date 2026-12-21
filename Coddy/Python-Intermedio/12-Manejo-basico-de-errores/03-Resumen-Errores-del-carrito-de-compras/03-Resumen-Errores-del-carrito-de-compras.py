def handle_shopping_cart(orders):
    # Crea un diccionario vacío para el carrito de compras
    cart = {}

    # Procesa cada pedido de la lista
    for order in orders:
        try:
            # Divide el pedido, comprueba el formato y la cantidad, luego añádelo al carrito
            if ":" not in order:
                print(f"Invalid format: {order}")
                continue
            item, qty_str = order.split(":", 1)
            quantity = int(qty_str)
            if quantity < 0:
                print(f"Negative quantity not allowed: {order}")
                continue
            if item in cart:
                cart[item] += quantity
            else:
                cart[item] = quantity

        except ValueError:
            # La cantidad no era un número
            print(f"Invalid quantity: {order}")

        except Exception as e:
            # Cualquier cosa inesperada
            print(f"Unexpected error: {e}")

    # Devuelve el carrito completado
    return cart
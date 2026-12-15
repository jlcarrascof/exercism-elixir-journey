def process_data(input_string):
    try:
        # Intenta convertir la cadena de entrada a un entero
        number = int(input_string)
        # Calcula 100 dividido por el valor de entrada
        result = 100 / number
        # Devuelve el resultado
        return result
    except ValueError:
        # Maneja el caso en el que la entrada no se puede convertir a un entero
        print("Input must be a number!")
    except ZeroDivisionError:
        # Maneja el caso en el que la entrada es cero
        print("Cannot divide by zero!")
    except:
        # Maneja cualquier otra excepción inesperada
        print("An unexpected error occurred!")
    return None
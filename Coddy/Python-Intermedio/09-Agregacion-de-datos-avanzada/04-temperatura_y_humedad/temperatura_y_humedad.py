temperatures = [72, 68, 75, 80, 65, 70, 78]
humidity = [60, 55, 65, 70, 50, 58, 62]

# TODO: Encuentra la temperatura más alta y la más baja de la lista 'temperatures' usando max() y min()
highest_temp = max(temperatures)
lowest_temp = min(temperatures)

# TODO: Encuentra la humedad más alta y la más baja de la lista 'humidity' usando max() y min()
highest_humidity = max(humidity)
lowest_humidity = min(humidity)

# TODO: Imprime la temperatura más alta. Asegúrate de incluir el símbolo de grados Fahrenheit (°F).
# Formato de ejemplo: "Highest temperature: 80°F"
print(f"Highest temperature: {highest_temp}°F")

# TODO: Imprime la temperatura más baja. Usa el mismo formato.
# Formato de ejemplo: "Lowest temperature: 65°F"
print(f"Lowest temperature: {lowest_temp}°F")

# TODO: Imprime la humedad más alta. Asegúrate de incluir el símbolo de porcentaje (%).
# Formato de ejemplo: "Highest humidity: 70%"
print(f"Highest humidity: {highest_humidity}%")

# TODO: Imprime la humedad más baja. Usa el mismo formato.
# Formato de ejemplo: "Lowest humidity: 50%"
print(f"Lowest humidity: {lowest_humidity}%")

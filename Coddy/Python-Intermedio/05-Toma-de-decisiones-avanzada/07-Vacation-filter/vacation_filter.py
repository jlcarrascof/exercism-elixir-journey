# Obtener las entradas del usuario
destination = input()
price = float(input())
nights = int(input())
family_preference = bool(int(input()))     # 1 para True, 0 para False
package_family_friendly = bool(int(input()))  # 1 para True, 0 para False

# Check if the package is suitable
# Condición 1: Verificar el destino
if (destination == "Hawaii" or destination == "Bahamas"):
    # Condición 2: Verificar el precio y las noches
    if (price < 2000 and nights >= 4):
        # Condición 3: Verificar la preferencia de amigabilidad familiar
        if (family_preference == package_family_friendly):
            print("Package is suitable")
        else:
            print("Package is not suitable")
    else:
        print("Package is not suitable")
else:
    print("Package is not suitable")

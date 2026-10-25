def check_sets(set1, set2):
    # Comprueba si set1 es un subconjunto de set2
    is_subset = set1.issubset(set2)

    # Comprueba si set2 es un superconjunto de set1
    is_superset = set2.issuperset(set1)

    # Comprueba si set1 es un subconjunto propio de set2
    is_proper_subset = set1 < set2

    # Comprueba si set2 es un superconjunto propio de set1
    is_proper_superset = set2 > set1

    # Devuelve un diccionario que contiene los resultados
    return {
        "is_subset": is_subset,
        "is_superset": is_superset,
        "is_proper_subset": is_proper_subset,
        "is_proper_superset": is_proper_superset
    }

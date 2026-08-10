# Ejercicio 3: Composición de Funciones

## Teoría Previa

La composición de funciones es un concepto poderoso en programación funcional. Consiste en combinar dos o más funciones para crear una nueva función que aplique las funciones en secuencia.

### Concepto de Composición

Si tienes dos funciones `f` y `g`, la composición `f ∘ g` (f después de g) significa:
1. Primero aplicas `g` al valor
2. Luego aplicas `f` al resultado de `g`

### En Elixir con Funciones Anónimas

```elixir
# Function that adds 1
add_1 = fn x -> x + 1 end

# Function that multiplies by 2
multiply_by_2 = fn x -> x * 2 end

# Manual composition: first add, then multiply
compose = fn x ->
  x |> add_1.() |> multiply_by_2.()
end

compose.(3)  # => 8 (3 + 1 = 4, 4 * 2 = 8)
```

### Función que Devuelve Funciones Combinadas

El patrón clave es crear una función que recibe otras funciones como parámetros y devuelve una nueva función que las combina:

```elixir
combine = fn func1, func2 ->
  fn value ->
    value
    |> func1.()
    |> func2.()
  end
end

add_and_multiply = combine.(add_1, multiply_by_2)
add_and_multiply.(3)  # => 8
```

### Operador Pipe (|>)

El operador pipe es esencial para la composición de funciones:
- Pasa el resultado de la expresión anterior como primer argumento a la siguiente
- Hace el código más legible y fácil de entender el flujo de datos

```elixir
# Without pipe
multiply_by_2.(add_1.(3))

# With pipe
3 |> add_1.() |> multiply_by_2.()
```

## Ejercicio Práctico

Crea un módulo llamado `FunctionComposition` con las siguientes funciones:

1. **`combine/2`**: Debe recibir dos funciones anónimas y devolver una nueva función que aplique ambas en orden (primero la primera, luego la segunda).

```elixir
add_1 = fn x -> x + 1 end
multiply_by_2 = fn x -> x * 2 end

combined = FunctionComposition.combine(add_1, multiply_by_2)
combined.(3)  # => 8 (3 + 1 = 4, 4 * 2 = 8)
```

2. **`combine_three/3`**: Debe recibir tres funciones anónimas y devolver una nueva función que las aplique en orden.

```elixir
add_1 = fn x -> x + 1 end
multiply_by_2 = fn x -> x * 2 end
subtract_3 = fn x -> x - 3 end

combined = FunctionComposition.combine_three(add_1, multiply_by_2, subtract_3)
combined.(4)  # => 7 (4 + 1 = 5, 5 * 2 = 10, 10 - 3 = 7)
```

3. **`create_transformer/2`**: Debe recibir dos valores numéricos y devolver una función que:
   - Primero sume el primer valor
   - Luego multiplique por el segundo valor

```elixir
transformer = FunctionComposition.create_transformer(5, 3)
transformer.(2)  # => 21 (2 + 5 = 7, 7 * 3 = 21)
transformer.(10) # => 45 (10 + 5 = 15, 15 * 3 = 45)
```

4. **`apply_operations/2`**: Debe recibir un número y una lista de funciones, y aplicar todas las funciones en orden al número.

```elixir
add_1 = fn x -> x + 1 end
multiply_by_2 = fn x -> x * 2 end
subtract_1 = fn x -> x - 1 end

operations = [add_1, multiply_by_2, subtract_1]
FunctionComposition.apply_operations(3, operations)
# => 7 (3 + 1 = 4, 4 * 2 = 8, 8 - 1 = 7)
```

## Cómo Ejecutar

1. Crea un archivo llamado `function_composition.ex` en la carpeta `05-secrets/complements/`
2. Implementa el módulo `FunctionComposition` con las cuatro funciones requeridas
3. Para probar tu solución, ejecuta en el terminal:

```bash
cd 05-secrets/complements
elixir function_composition.ex
```

O si prefieres usar el modo interactivo:

```bash
cd 05-secrets/complements
iex function_composition.ex
```

Luego en IEx puedes probar:

```elixir
iex> add_1 = fn x -> x + 1 end
iex> multiply_by_2 = fn x -> x * 2 end
iex> combined = FunctionComposition.combine(add_1, multiply_by_2)
iex> combined.(3)
8
iex> transformer = FunctionComposition.create_transformer(5, 3)
iex> transformer.(2)
21
```

## Objetivo de Aprendizaje

Este ejercicio te ayudará a entender:
- Cómo componer funciones para crear transformaciones complejas
- El patrón de funciones que devuelven funciones (higher-order functions)
- Cómo usar el operador pipe para encadenar operaciones
- Cómo pasar funciones como argumentos a otras funciones
- La importancia del orden en la composición de funciones
- Cómo crear transformaciones reutilizables y componibles

Este es un concepto fundamental que te preparará directamente para la función `secret_combine/2` del challenge principal.

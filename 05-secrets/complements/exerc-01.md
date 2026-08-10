# Ejercicio 1: Funciones Anónimas Básicas

## Teoría Previa

Las funciones anónimas en Elixir son un concepto fundamental. A diferencia de las funciones con nombre (que se definen con `def`), las funciones anónimas:

1. **No tienen nombre**: Se crean con `fn ... end`
2. **Son valores**: Pueden ser asignadas a variables, pasadas como argumentos, etc.
3. **Se invocan con `.`**: Para llamarlas necesitas usar un punto entre la variable y los argumentos

### Sintaxis Básica

```elixir
# Full syntax
my_function = fn parameter ->
  parameter + 1
end

my_function.(5)  # => 6

# Shorthand syntax (capture operator)
my_function = &(&1 + 1)

my_function.(5)  # => 6
```

### Conceptos Clave

- **`fn`**: Palabra reservada para iniciar una función anónima
- **`->`**: Separa los parámetros del cuerpo de la función
- **`end`**: Termina la función anónima
- **`&1`**: Referencia al primer parámetro en la sintaxis abreviada
- **`.`**: Necesario para invocar la función anónima

## Ejercicio Práctico

Crea un módulo llamado `AnonymousFunctions` con las siguientes funciones:

1. **`create_adder/1`**: Debe recibir un número y devolver una función anónima que sume ese número a cualquier argumento que reciba.

```elixir
adder_of_5 = AnonymousFunctions.create_adder(5)
adder_of_5.(3)  # => 8
adder_of_5.(10) # => 15
```

2. **`create_multiplier/1`**: Debe recibir un número y devolver una función anónima que multiplique ese número por cualquier argumento que reciba.

```elixir
multiplier_by_3 = AnonymousFunctions.create_multiplier(3)
multiplier_by_3.(4)  # => 12
multiplier_by_3.(7)  # => 21
```

3. **`create_power/1`**: Debe recibir un número y devolver una función anónima que eleve cualquier argumento a la potencia de ese número.

```elixir
power_of_2 = AnonymousFunctions.create_power(2)
power_of_2.(3)  # => 9
power_of_2.(4)  # => 16
```

## Cómo Ejecutar

1. Crea un archivo llamado `anonymous_functions.ex` en la carpeta `05-secrets/complements/`
2. Implementa el módulo `AnonymousFunctions` con las tres funciones requeridas
3. Para probar tu solución, ejecuta en el terminal:

```bash
cd 05-secrets/complements
elixir anonymous_functions.ex
```

O si prefieres usar el modo interactivo:

```bash
cd 05-secrets/complements
iex anonymous_functions.ex
```

Luego en IEx puedes probar:

```elixir
iex> adder = AnonymousFunctions.create_adder(5)
iex> adder.(3)
8
iex> multiplier = AnonymousFunctions.create_multiplier(3)
iex> multiplier.(4)
12
```

## Objetivo de Aprendizaje

Este ejercicio te ayudará a entender:
- Cómo crear funciones anónimas
- Cómo devolver funciones desde otras funciones
- Cómo invocar funciones anónimas almacenadas en variables
- El concepto de "closure" (una función que "recuerda" el valor de las variables externas)

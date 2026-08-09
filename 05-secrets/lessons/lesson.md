# Introducción

## Funciones Anónimas

Las funciones son tratadas como ciudadanos de primera clase en Elixir. Esto significa que:

- Las funciones con nombre y anónimas pueden ser asignadas a variables.
- Las funciones con nombre y anónimas pueden ser pasadas como datos como argumentos y valores de retorno.
- Las funciones anónimas pueden ser creadas dinámicamente.

Las funciones anónimas, en contraste con las funciones con nombre, no tienen una referencia estática disponible para ellas, solo están disponibles si son asignadas a una variable o invocadas inmediatamente.

Podríamos usar funciones anónimas para:

- Ocultar datos usando el alcance léxico (también conocido como closure).
- Crear funciones dinámicamente en tiempo de ejecución.

Las funciones anónimas comienzan con la palabra reservada `fn`, los argumentos se separan del cuerpo de la función con el token `->`, y terminan con `end`. Al igual que con las funciones con nombre, la última expresión en la función se devuelve implícitamente a la función que la llama.

Para invocar una referencia de función, debes usar un `.` entre la variable de referencia y la lista de argumentos:

```elixir
function_variable = fn param ->
  param + 1
end

function_variable.(1)
# => 2
```

Incluso puedes usar la notación abreviada de captura para hacer esto más conciso:

```elixir
variable = &(&1 + 1)

variable.(1)
# => 2
```

## Manipulación de Bits

Elixir soporta muchas funciones para trabajar con bits que se encuentran en el módulo `Bitwise`.

- `band/2`: AND bit a bit
- `bsl/2`: DESPLAZAMIENTO A LA IZQUIERDA bit a bit
- `bsr/2`: DESPLAZAMIENTO A LA DERECHA bit a bit
- `bxor/2`: XOR bit a bit
- `bor/2`: OR bit a bit
- `bnot/1`: NOT bit a bit

Aquí tienes un ejemplo de cómo usar una función bit a bit:

```elixir
Bitwise.bsl(1, 3)
# => 8
```

Todas las funciones bit a bit solo funcionan con enteros.

Si estás ejecutando Elixir versión 1.9 o inferior, necesitarás llamar a `require Bitwise` al comienzo de la definición del módulo para poder usar el módulo `Bitwise`.

# Instrucciones

En este ejercicio, te han encargado escribir el software para un dispositivo de encriptación que funciona realizando transformaciones sobre datos. Necesitas una manera de crear flexiblemente funciones complicadas combinando funciones más simples.

Para cada tarea, devuelve una función anónima que pueda ser invocada desde el alcance que la llama.

Todas las funciones deben esperar argumentos enteros. Los enteros también son adecuados para realizar operaciones bit a bit en Elixir.

## Implementar Secrets.secret_add/1

Debe devolver una función que toma un argumento y le suma el argumento pasado a `secret_add`.

```elixir
adder = Secrets.secret_add(3)
adder.(2)
# => 5
```

## Implementar Secrets.secret_subtract/1

Debe devolver una función que toma un argumento y resta el secreto pasado a `secret_subtract` de ese argumento.

```elixir
subtractor = Secrets.secret_subtract(2)
subtractor.(3)
# => 1
```

## Implementar Secrets.secret_multiply/1

Debe devolver una función que toma un argumento y lo multiplica por el secreto pasado a `secret_multiply`.

```elixir
multiplier = Secrets.secret_multiply(7)
multiplier.(3)
# => 21
```

## Implementar Secrets.secret_divide/1

Debe devolver una función que toma un argumento y lo divide por el secreto pasado a `secret_divide`.

```elixir
divider = Secrets.secret_divide(3)
divider.(32)
# => 10
```

Haz uso de la división entera para que la salida sea compatible con la entrada esperada de las otras funciones.

## Implementar Secrets.secret_and/1

Debe devolver una función que toma un argumento y realiza una operación AND bit a bit sobre él y el secreto pasado a `secret_and`.

```elixir
ander = Secrets.secret_and(1)
ander.(2)
# => 0
```

## Implementar Secrets.secret_xor/1

Debe devolver una función que toma un argumento y realiza una operación XOR bit a bit sobre él y el secreto pasado a `secret_xor`.

```elixir
xorer = Secrets.secret_xor(1)
xorer.(3)
# => 2
```

## Implementar Secrets.secret_combine/2

Debe devolver una función que toma un argumento y le aplica las dos funciones pasadas a `secret_combine` en orden.

```elixir
add_one = Secrets.secret_add(1)
multiply_by_2 = Secrets.secret_multiply(2)
combined = Secrets.secret_combine(add_one, multiply_by_2)

combined.(3)
# => 8
```

## Cómo depurar

Para ayudar con la depuración, puedes usar el hecho de que toda la salida de la consola será capturada y mostrada en la ventana de resultados de las pruebas. Puedes generar cualquier valor pasándolo a `IO.inspect`.

`IO.inspect` devuelve el valor sin cambios, lo que lo hace especialmente útil para inspeccionar valores intermedios en cadenas de llamadas a funciones.

```elixir
"hello"
|> String.upcase()
|> IO.inspect()
|> String.split("", trim: true)
```

Ten en cuenta que por razones de seguridad, la salida para cada prueba se truncará después de 500 caracteres.

# Ejercicio 2: Operaciones Bit a Bit (Bitwise)

## Teoría Previa

Las operaciones bit a bit (bitwise) trabajan directamente con los bits de los números enteros. Elixir proporciona el módulo `Bitwise` con varias funciones para estas operaciones.

### Operaciones Bit a Bit Básicas

```elixir
# Bitwise AND (&)
Bitwise.band(5, 3)  # => 1
# 5 = 101 in binary
# 3 = 011 in binary
# Result: 001 = 1

# Bitwise OR (|)
Bitwise.bor(5, 3)   # => 7
# 5 = 101 in binary
# 3 = 011 in binary
# Result: 111 = 7

# Bitwise XOR (^)
Bitwise.bxor(5, 3)  # => 6
# 5 = 101 in binary
# 3 = 011 in binary
# Result: 110 = 6

# Bitwise NOT (~)
Bitwise.bnot(5)     # => -6
# Inverts all bits

# Bitwise SHIFT LEFT (<<)
Bitwise.bsl(1, 3)   # => 8
# 1 = 001 in binary
# Shifts 3 positions to the left: 1000 = 8

# Bitwise SHIFT RIGHT (>>)
Bitwise.bsr(8, 3)   # => 1
# 8 = 1000 in binary
# Shifts 3 positions to the right: 0001 = 1
```

### Importante

- **Solo funcionan con enteros**: Las operaciones bit a bit no funcionan con floats
- **Versión de Elixir**: Si usas Elixir 1.9 o inferior, necesitas `require Bitwise` al inicio del módulo
- **Notación import**: Puedes usar `import Bitwise` para evitar escribir `Bitwise.` antes de cada función

### Conceptos Clave

- **band/2**: AND bit a bit - resultado es 1 solo si ambos bits son 1
- **bor/2**: OR bit a bit - resultado es 1 si al menos un bit es 1
- **bxor/2**: XOR bit a bit - resultado es 1 si los bits son diferentes
- **bnot/1**: NOT bit a bit - invierte todos los bits
- **bsl/2**: Desplazamiento a la izquierda - multiplica por 2^n
- **bsr/2**: Desplazamiento a la derecha - divide por 2^n

## Ejercicio Práctico

Crea un módulo llamado `BitwiseOperations` con las siguientes funciones:

1. **`check_even/1`**: Debe recibir un número y devolver `true` si es par, `false` si es impar. Usa operaciones bit a bit.

```elixir
BitwiseOperations.check_even(4)   # => true
BitwiseOperations.check_even(7)   # => false
```

2. **`invert_bits/1`**: Debe recibir un número y devolver el resultado de invertir todos sus bits usando NOT.

```elixir
BitwiseOperations.invert_bits(5)   # => -6
BitwiseOperations.invert_bits(0)   # => -1
```

3. **`shift_left/2`**: Debe recibir un número y una cantidad de posiciones, y devolver el resultado de desplazar los bits a la izquierda esa cantidad de veces.

```elixir
BitwiseOperations.shift_left(1, 3)  # => 8
BitwiseOperations.shift_left(2, 4)  # => 32
```

4. **`apply_mask/2`**: Debe recibir un número y una máscara, y devolver el resultado de aplicar AND bit a bit entre ellos.

```elixir
BitwiseOperations.apply_mask(15, 7)  # => 7
# 15 = 1111, 7 = 0111, result = 0111 = 7
```

## Cómo Ejecutar

1. Crea un archivo llamado `bitwise_operations.ex` en la carpeta `05-secrets/complements/`
2. Implementa el módulo `BitwiseOperations` con las cuatro funciones requeridas
3. Para probar tu solución, ejecuta en el terminal:

```bash
cd 05-secrets/complements
elixir bitwise_operations.ex
```

O si prefieres usar el modo interactivo:

```bash
cd 05-secrets/complements
iex bitwise_operations.ex
```

Luego en IEx puedes probar:

```elixir
iex> BitwiseOperations.check_even(4)
true
iex> BitwiseOperations.invert_bits(5)
-6
iex> BitwiseOperations.shift_left(1, 3)
8
iex> BitwiseOperations.apply_mask(15, 7)
7
```

## Objetivo de Aprendizaje

Este ejercicio te ayudará a entender:
- Cómo funcionan las operaciones bit a bit
- El sistema binario y cómo los números se representan en bits
- Cómo usar el módulo `Bitwise` de Elixir
- Aplicaciones prácticas de operaciones bit a bit (como verificar paridad)
- Cómo las operaciones bit a bit pueden ser más eficientes que operaciones aritméticas

# Las variables ya están definidas para ti
x = true
y = false
z = true
a = false

# TODO: Evalúa cada expresión e imprime el resultado en una línea separada
# Recuerda la precedencia de operadores: ! primero, luego &&, después ||

# 1. x || y && z
puts x || y && z

# 2. !y && z
puts !y && z

# 3. x && y || z
puts x && y || z

# 4. !a || y && z
puts !a || y && z

# 5. x && !y && z
puts x && !y && z

# 6. (x || y) && a
puts (x || y) && a

# 7. x || (y && a)
puts x || (y && a)

# 8. !(x && y) || z
puts !(x && y) || z

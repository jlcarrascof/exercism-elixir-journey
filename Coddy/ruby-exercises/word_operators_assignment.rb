p = true
q = false
r = true

# TODO: Imprime p and q usando puts((...))
v = (p and q)
puts v

# TODO: Imprime p or q usando puts((...))
v = (p or q)
puts v

# TODO: Imprime not q usando puts((...))
v = (not q)
puts v

# TODO: Asigna r1 = p and q, luego imprime r1
# r1 queda true: la asignación (r1 = p) ocurre antes que and
r1 = p and q
puts r1

# TODO: Asigna r2 = q or r, luego imprime r2
# r2 queda false: r2 = q antes que or
r2 = q or r
puts r2

# TODO: Imprime r and q usando puts((...))
v = (r and q)
puts v

# TODO: Imprime q or r usando puts((...))
v = (q or r)
puts v

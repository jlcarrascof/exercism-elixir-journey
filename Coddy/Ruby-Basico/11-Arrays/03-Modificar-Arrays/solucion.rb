# Array inicial
tasks = ["email", "meeting", "lunch", "report", "call"]

# Lee las entradas
index = gets.chomp.to_i
new_value = gets.chomp
value_to_delete = gets.chomp

# 1. Reemplaza el elemento en el índice indicado por el nuevo valor
tasks[index] = new_value

# 2. Añade al final el texto exacto de las instrucciones usando push
tasks.push("review")

# 3. Añade "planning" al final usando el operador shovel <<
tasks << "planning"

# 4. Elimina el último elemento usando pop
tasks.pop

# 5. Elimina el primer elemento usando shift
tasks.shift

# 6. Elimina todas las apariciones del valor especificado usando delete
tasks.delete(value_to_delete)

# Imprime el array final
puts tasks

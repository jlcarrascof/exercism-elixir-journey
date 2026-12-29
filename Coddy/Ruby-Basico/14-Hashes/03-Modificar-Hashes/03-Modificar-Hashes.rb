# Lee la entrada
name = gets.chomp
initial_grade = gets.to_i
new_grade = gets.to_i
key_value_pair = gets.chomp

# TODO: Escribe tu código a continuación
# 1. Crea un hash llamado 'student' con las claves "name" y "grade"
# 2. Actualiza la clave "grade" con el nuevo valor de la nota
# 3. Analiza key_value_pair y añádelo al hash
# 4. Elimina la clave "name" y guarda el valor eliminado
student = {
    "name" => name,
    "grade" => initial_grade
}
student["grade"] = new_grade
key, value = key_value_pair.split(":", 2)
student[key] = value
removed_name = student.delete("name")

# Muestra el nombre eliminado
puts removed_name
# Muestra el hash final
puts student

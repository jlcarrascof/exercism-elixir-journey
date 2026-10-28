# Leer la entrada
name = gets.chomp
age = gets.chomp.to_i

# TODO: Define el método introduce a continuación
def introduce(name, age)
  puts "My name is #{name} and I am #{age} years old."
end

# Llama al método con los valores de entrada
introduce(name, age)

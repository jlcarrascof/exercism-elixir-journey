// TODO: Escribe tu código aquí
// Crea la función getTypeInfo que recibe un parámetro de tipo any y devuelve una cadena
function getTypeInfo(value: any): string {
    return typeof value;
}

// Prueba la función con los valores requeridos e imprime cada resultado
console.log(getTypeInfo("Hello"));
console.log(getTypeInfo(42));
console.log(getTypeInfo(true));
console.log(getTypeInfo(null));

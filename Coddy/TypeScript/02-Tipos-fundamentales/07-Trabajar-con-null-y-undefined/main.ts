// TODO: Escribe tu código aquí
// Crea la función getStringLength que acepta string | null y devuelve number
function getStringLength(value: string | null): number {
    if (value === null) {
        return 0;
    }
    return value.length;
}

// Prueba la función con los valores requeridos e imprime los resultados
console.log(getStringLength("Hello TypeScript"));
console.log(getStringLength(null));
console.log(getStringLength("TS"));

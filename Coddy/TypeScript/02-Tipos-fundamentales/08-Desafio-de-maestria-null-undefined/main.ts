// TODO: escribe la función describe
// Recibe un parámetro de tipo string | null | undefined y devuelve una cadena
function describe(value: string | null | undefined): string {
    if (value === null) {
        // Devuelve "null" si el valor es null
        return "null";
    }
    if (value === undefined) {
        // Devuelve "undefined" si el valor es undefined
        return "undefined";
    }
    // De lo contrario, devuelve "length " seguido de la longitud del valor
    return `length ${value.length}`;
}

console.log(describe("TypeScript"));
console.log(describe(null));
console.log(describe(undefined));
console.log(describe(""));

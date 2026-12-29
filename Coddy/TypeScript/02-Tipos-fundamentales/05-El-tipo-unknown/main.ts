// Crea la variable userInput con tipo unknown
let userInput: unknown = "TypeScript";

// TODO: Escribe tu código aquí
// Usa typeof para verificar si userInput es una cadena
if (typeof userInput === "string") {
    // Si es una cadena, imprime la versión en mayúsculas
    console.log(userInput.toUpperCase());
} else {
    // Si no es una cadena, imprime "Not a string"
    console.log("Not a string");
}

let a: unknown = "Hello";
let b: unknown = 21;
let c: unknown = true;

if (typeof a === "string") {
    console.log(a.toUpperCase());
} else {
    console.log("Not a string");
}

// TODO: comprueba b con typeof
if (typeof b === "string") {
    // si es un string, imprime su versión en mayúsculas
    console.log(b.toUpperCase());
} else if (typeof b === "number") {
    // si es un number, imprime el doble
    console.log(b * 2);
} else {
    // de lo contrario imprime "Not a string or number"
    console.log("Not a string or number");
}

// TODO: comprueba c con typeof
if (typeof c === "boolean") {
    // si es un boolean, imprime su negación (!c)
    console.log(!c);
} else {
    // de lo contrario imprime "Not a boolean"
    console.log("Not a boolean");
}

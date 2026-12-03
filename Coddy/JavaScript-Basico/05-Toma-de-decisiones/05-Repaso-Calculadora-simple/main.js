let n1 = parseInt(inp[0]) // No cambies esta línea
let n2 = parseInt(inp[1]) // No cambies esta línea
let op = inp[2] // No cambies esta línea
let result = 0

// Escribe tu código aquí
if (op === '+') {
    result = n1 + n2;
} else if (op === '-') {
    result = n1 - n2;
} else if (op === '/') {
    result = n1 / n2;
} else if (op === '*') {
    result = n1 * n2;
}

// No cambies la línea de abajo
console.log(`result = ${result}`)

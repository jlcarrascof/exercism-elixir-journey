let wind = parseInt(inp); // No cambies esta línea
let condition = "unset";
// Escribe tu código debajo
if (wind < 8) {
    condition = "Calm";
} else if (wind >= 8 && wind <= 31) {
    condition = "Breeze";
} else if (wind >= 32 && wind <= 63) {
    condition = "Gale";
} else {
    condition = "Storm";
}

// No cambies la línea de abajo
console.log(`condition = ${condition}`);

let rainfall = parseInt(inp); // No cambies esta línea
let rainCondition = "unset";
// Escribe tu código debajo
if (rainfall < 1) {
    rainCondition = "Dry";
} else if (rainfall >= 1 && rainfall <= 10) {
    rainCondition = "Light Rain";
} else if (rainfall >= 11 && rainfall <= 50) {
    rainCondition = "Moderate Rain";
} else {
    rainCondition = "Heavy Rain";
}

// No cambies la línea de abajo
console.log(rainCondition);

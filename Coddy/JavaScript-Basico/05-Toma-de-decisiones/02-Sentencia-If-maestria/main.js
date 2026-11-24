let temperature = 25;
let message = ""; // Establece el mensaje basado en la temperatura

// Agrega tus sentencias if debajo
if (temperature > 30) {
    message = "Too hot!";
}
if (temperature < 10) {
    message = "Too cold!";
}
if (temperature >= 10 && temperature <= 30) {
    message = "Just right!";
}

console.log(message); // Esto mostrará el resultado

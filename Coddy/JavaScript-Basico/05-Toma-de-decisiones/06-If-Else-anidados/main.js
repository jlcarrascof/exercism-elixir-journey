let age = parseInt(inp[0]); // No cambies esta línea
let hasAdult = inp[1] === "true"; // No cambies esta línea

// Escribe tu código a continuación
if (age < 10) {
    console.log("Sorry, you are too young");
} else if (age < 13) {
    if (hasAdult) {
        console.log("You can enter with adult supervision!");
    } else {
        console.log("Sorry, you need an adult with you");
    }
} else {
    console.log("You can enter by yourself!");
}

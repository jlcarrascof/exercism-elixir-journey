// Obtén el comando del usuario
let command = inp;

// Crea una variable para almacenar el mensaje
let message;

switch (command) {
    // Escribe tu código aquí
    case "start":
        message = "System starting";
        break;
    case "stop":
        message = "System stopping";
        break;
    case "pause":
        message = "System paused";
        break;
    case "resume":
        message = "System resuming";
        break;
    default:
        message = "Unknown command";
        break;
}

// Imprime el mensaje
console.log(message);

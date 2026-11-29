<?php
// Lee la entrada
$greeting = trim(fgets(STDIN));
$name = trim(fgets(STDIN));
$punctuation = trim(fgets(STDIN));

// TODO: Escribe tu código a continuación
// Inicializa $message con el saludo
// Usa .= para añadir un espacio y el nombre
// Usa .= para añadir el signo de puntuación
$message = $greeting;
$message .= ' ' . $name;
$message .= $punctuation;

// Muestra el resultado
echo $message;
?>
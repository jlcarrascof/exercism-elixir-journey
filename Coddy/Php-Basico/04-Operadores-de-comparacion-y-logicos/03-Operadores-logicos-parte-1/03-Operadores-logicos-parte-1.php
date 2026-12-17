<?php
// Lee los valores de entrada
$age = intval(fgets(STDIN));
$hasTicket = trim(fgets(STDIN));
$isMember = trim(fgets(STDIN));
$hasInvitation = trim(fgets(STDIN));

// TODO: Convierte los valores de cadena a booleanos comparándolos con "true"
$hasTicket = ($hasTicket === "true");
$isMember = ($isMember === "true");
$hasInvitation = ($hasInvitation === "true");

// TODO: Comprueba si la persona puede entrar al evento (tiene al menos 18 años Y tiene entrada)
$canEnter = ($age >= 18 && $hasTicket);

// TODO: Comprueba si la persona puede entrar gratis (es miembro O tiene una invitación)
$freeEntry = ($isMember || $hasInvitation);

// Muestra los resultados usando var_dump()
var_dump($canEnter);
var_dump($freeEntry);

?>

<?php
// Lee la entrada
$stringValue = trim(fgets(STDIN));
$intValue = intval(trim(fgets(STDIN)));

// TODO: Escribe tu código a continuación
// Usa var_dump() para imprimir el resultado de cada comparación en una línea nueva:
// 1. Igualdad no estricta (==)
var_dump($stringValue == $intValue);
// 2. Igualdad estricta (===)
var_dump($stringValue === $intValue);
// 3. Desigualdad no estricta (!=)
var_dump($stringValue != $intValue);
// 4. Desigualdad estricta (!==)
var_dump($stringValue !== $intValue);

?>

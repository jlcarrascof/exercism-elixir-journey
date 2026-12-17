<?php
// Lee la entrada
$score = intval(fgets(STDIN));
$passingMark = intval(fgets(STDIN));

// TODO: Escribe tu código a continuación
// Usa operadores de comparación y var_dump() para comprobar:
// 1. Si score es mayor que passingMark
// 2. Si score es menor que passingMark
// 3. Si score es mayor o igual que passingMark
// 4. Si score es menor o igual que passingMark
var_dump($score > $passingMark);
var_dump($score < $passingMark);
var_dump($score >= $passingMark);
var_dump($score <= $passingMark);

?>

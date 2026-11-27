<?php
// Lee la entrada
$dividend = intval(fgets(STDIN));
$divisor = intval(fgets(STDIN));

// TODO: Escribe tu código a continuación para calcular el resto
$remainder = $dividend % $divisor;

// Muestra el resultado
echo $remainder;
?>
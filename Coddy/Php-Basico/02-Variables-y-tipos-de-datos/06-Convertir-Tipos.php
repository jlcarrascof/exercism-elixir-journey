<?php
// Leer la entrada
$firstNumber = trim(fgets(STDIN));
$secondNumber = trim(fgets(STDIN));

// Convertir $secondNumber a int
$secondNumber = (int)$secondNumber;

// Calcular el resultado
$result = $firstNumber * $secondNumber;

echo $result;
?>

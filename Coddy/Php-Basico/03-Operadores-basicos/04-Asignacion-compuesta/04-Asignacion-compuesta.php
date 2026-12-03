<?php
// Lee la entrada
$startingValue = intval(fgets(STDIN));
$adjustmentAmount = intval(fgets(STDIN));

// Guarda el valor inicial en $total
$total = $startingValue;

// TODO: Escribe tu código a continuación
// Usa operadores de asignación combinados para:
// 1. Suma el importe del ajuste a $total
// 2. Multiplica $total por 3
// 3. Resta 10 de $total
$total += $adjustmentAmount;
$total *= 3;
$total -= 10;

// Muestra el resultado
echo $total;
?>
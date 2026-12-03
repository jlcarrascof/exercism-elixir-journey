<?php
// Lee la entrada
$price = intval(fgets(STDIN));
$quantity = intval(fgets(STDIN));
$discount = intval(fgets(STDIN));

// TODO: Escribe tu código a continuación para calcular el costo total
$total = ($price * $quantity) - $discount;

// Muestra el resultado
echo $total;
?>
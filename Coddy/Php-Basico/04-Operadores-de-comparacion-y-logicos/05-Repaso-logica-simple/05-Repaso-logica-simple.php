<?php
// Lee los valores de entrada
$age = intval(fgets(STDIN));
$balance = intval(fgets(STDIN));
$isStudentStr = trim(fgets(STDIN));
$hasPromoCodeStr = trim(fgets(STDIN));
$itemPrice = intval(fgets(STDIN));

// Convierte los valores de cadena a booleanos
$isStudent = $isStudentStr === "true";
$hasPromoCode = $hasPromoCodeStr === "true";

// TODO: Escribe tu código a continuación
// 1. Comprueba si la persona cumple los requisitos para obtener un descuento para jóvenes
var_dump($age < 25 && $isStudent);
// 2. Comprueba si la persona puede pagar el artículo con un descuento
var_dump($balance >= $itemPrice || ($balance >= $itemPrice / 2 && $hasPromoCode));
// 3. Comprueba si la persona tiene prioridad al pagar
var_dump(($age >= 65 || $isStudent) && $balance > 0 && !$hasPromoCode);

?>

<?php
// Lee los valores de entrada
$temperature = intval(fgets(STDIN));
$isRainingStr = trim(fgets(STDIN));
$hasUmbrellaStr = trim(fgets(STDIN));
$hasRaincoatStr = trim(fgets(STDIN));

// TODO: Convierte los valores de cadena en booleanos comparándolos con "true"
$isRaining = ($isRainingStr === "true");
$hasUmbrella = ($hasUmbrellaStr === "true");
$hasRaincoat = ($hasRaincoatStr === "true");

// TODO: Evalúa e imprime las tres condiciones usando var_dump():
// 1. Comprueba si NO está lloviendo
var_dump(!$isRaining);
// 2. Comprueba si la persona debe quedarse dentro (llueve Y no tiene paraguas NI impermeable)
var_dump($isRaining && !$hasUmbrella && !$hasRaincoat);
// 3. Comprueba si la persona puede salir cómodamente
var_dump($temperature >= 15 && (!$isRaining || $hasUmbrella || $hasRaincoat));

?>

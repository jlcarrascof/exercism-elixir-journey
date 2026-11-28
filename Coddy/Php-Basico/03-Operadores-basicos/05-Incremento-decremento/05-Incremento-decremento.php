<?php
// Lee la entrada
$counter = intval(fgets(STDIN));

// TODO: Escribe tu código a continuación
// 1. Imprime el valor de $counter++ (posincremento)
echo $counter++ . PHP_EOL;

// 2. Imprime el valor actual de $counter
echo $counter . PHP_EOL;

// 3. Imprime el valor de ++$counter (preincremento)
echo ++$counter . PHP_EOL;

// 4. Decrementa $counter usando -- (no es necesario imprimir)
$counter--;

// 5. Imprime el valor final de $counter
echo $counter;
?>
<?php
// Lee la entrada
$basePrice = intval(fgets(STDIN));
$taxPercent = intval(fgets(STDIN));
$quantity = intval(fgets(STDIN));

// TODO: Escribe tu código a continuación
// 1. Comienza con el precio base
// 2. Añade el impuesto (basePrice * taxPercent / 100)
// 3. Multiplica por quantity
// 4. Resta un descuento de 15
// 5. Añade el costo de envío (quantity ** 2)

$priceWithTax = $basePrice + ($basePrice * $taxPercent / 100);
$total = $priceWithTax * $quantity;
$totalWithDiscount = $total - 15;
$finalTotal = $totalWithDiscount + ($quantity ** 2);

// Muestra el total final
echo $finalTotal;
?>
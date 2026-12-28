// TODO: declara product, unitPrice, quantity, hasDiscount, discountAmount usando inferencia de tipos (sin anotaciones)
const product = "Keyboard";
const unitPrice = 45;
const quantity = 3;
const hasDiscount = true;
const discountAmount = 15;

// TODO: calcula subtotal como unitPrice * quantity
const subtotal = unitPrice * quantity;

// TODO: calcula total: resta discountAmount de subtotal si hasDiscount es true, de lo contrario añádelo
const total = hasDiscount ? subtotal - discountAmount : subtotal + discountAmount;

console.log(product);
console.log(subtotal);
console.log(total);
console.log(hasDiscount);

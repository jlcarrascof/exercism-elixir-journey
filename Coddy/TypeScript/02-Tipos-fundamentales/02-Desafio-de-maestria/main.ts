let itemName: string = 'Notebook';
let unitPrice: number = 25;
let quantity: number = 4;
let isDiscounted: boolean = true;

// TODO: calcula el total, restando 15 cuando isDiscounted es true
let total: number = unitPrice * quantity - (isDiscounted ? 15 : 0);

console.log(itemName);
console.log(total);
console.log(isDiscounted);

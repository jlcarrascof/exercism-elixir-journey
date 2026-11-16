// Inicializa las variables
let hasLicense = true
let hasSpace = false
let hasExperience = true

// Calcula las condiciones
let canSellRegularPet = (hasLicense || hasExperience) && hasSpace
let canSellExoticPet = (hasLicense && hasExperience) && hasSpace
let cannotSellAnyPet = (!hasLicense && !hasExperience) || !hasSpace

// No elimines las líneas de abajo
console.log("Can sell regular pet:", canSellRegularPet)
console.log("Can sell exotic pet:", canSellExoticPet)
console.log("Cannot sell any pet:", cannotSellAnyPet)

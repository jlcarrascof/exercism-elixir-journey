// Inicializa las variables
let hasLicense = true
let hasInsurance = false
let hasExperience = true

// Calcula las condiciones
let canDriveCar = (hasLicense && hasInsurance) || (hasLicense && hasExperience)
let canDriveMotorcycle = hasLicense && hasInsurance && hasExperience
let cannotDriveAny = !hasLicense || (!hasInsurance && !hasExperience)

// No borres las líneas siguientes
console.log("Can drive car:", canDriveCar)
console.log("Can drive motorcycle:", canDriveMotorcycle)
console.log("Cannot drive any:", cannotDriveAny)

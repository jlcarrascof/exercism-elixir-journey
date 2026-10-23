package main

import "fmt"

// calculateCalories determina cuántas calorías se queman durante una actividad
// Parámetros:
// - activity: el tipo de ejercicio ("running", "swimming", "cycling", o cualquier otra actividad)
// - duration: cuánto tiempo se realizó la actividad (en minutos)
// - intensity: un multiplicador que representa qué tan intenso fue el entrenamiento (1.0 es normal)
// Retorna:
// - el total de calorías quemadas
func calculateCalories(activity string, duration int, intensity float64) float64 {
    // TODO: Implementar esta función para calcular las calorías quemadas basándose en:
    // 1. Determinar la tasa base de calorías por minuto según el tipo de actividad:
    //    - "running" quema 10 calorías por minuto con una intensidad de 1.0
    //    - "swimming" quema 8 calorías por minuto con una intensidad de 1.0
    //    - "cycling" quema 7 calorías por minuto con una intensidad de 1.0
    //    - Cualquier otra actividad quema 5 calorías por minuto con una intensidad de 1.0
    // 2. Calcular las calorías totales como: calorías base × duration × intensity
    // 3. Retornar las calorías calculadas
    
    var baseCalories float64
    
    switch activity {
    case "running":
        baseCalories = 10
    case "swimming":
        baseCalories = 8
    case "cycling":
        baseCalories = 7
    default:
        baseCalories = 5
    }
    
    return baseCalories * float64(duration) * intensity
}

func main() {
    // Probar la función con diferentes actividades
    fmt.Println("Running for 30 minutes at intensity 1.2:", calculateCalories("running", 30, 1.2))
    fmt.Println("Swimming for 45 minutes at intensity 1.0:", calculateCalories("swimming", 45, 1.0))
    fmt.Println("Cycling for 60 minutes at intensity 1.5:", calculateCalories("cycling", 60, 1.5))
    fmt.Println("Yoga for 60 minutes at intensity 0.8:", calculateCalories("yoga", 60, 0.8))
}

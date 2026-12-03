package main

import "fmt"

// getGreeting devuelve un saludo basado en la hora del día
func getGreeting(hour int) string {
    // TODO: Devolver "Good morning" si la hora es menor que 12
    // TODO: Devolver "Good afternoon" si la hora está entre 12 y 17 (inclusive)
    // TODO: Devolver "Good evening" para todas las demás horas
    
    // Tu código aquí
    if hour < 12 {
        return "Good morning"
    } else if hour >= 12 && hour <= 17 {
        return "Good afternoon"
    } else {
        return "Good evening"
    }
    
}

func main() {
    // Probar la función con diferentes horas
    morningHour := 8
    afternoonHour := 15
    eveningHour := 20
    
    fmt.Println("At", morningHour, "hours:", getGreeting(morningHour))
    fmt.Println("At", afternoonHour, "hours:", getGreeting(afternoonHour))
    fmt.Println("At", eveningHour, "hours:", getGreeting(eveningHour))
}

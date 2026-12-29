#include <stdio.h>

int main() {
    // Inicializa las variables
    int isSunny = 1;
    float windSpeed = 5.4;
    int temperature = 23;
    int solarPanelOutput = 9;
    int isCloudy = 0;

    // Crea la expresión lógica
    int isGoodDay = isSunny && windSpeed < 10 && solarPanelOutput < 15 && (temperature > 20 || !isCloudy);

    // No cambies nada de lo que sigue
    if (isGoodDay) {
        printf("Good day for solar energy\n");
    } else {
        printf("Not ideal for solar energy\n");
    }

    return 0;
}

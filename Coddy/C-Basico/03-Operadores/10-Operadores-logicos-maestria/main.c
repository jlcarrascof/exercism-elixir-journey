#include <stdio.h>

int checkEligibility(float gpa, int creditHours, int hasViolations, int hasRecommendations) {
    // Escribe tu código aquí para comprobar si se cumplen los requisitos
    // Devuelve 1 si se cumplen los requisitos, 0 si no se cumplen
    return (gpa >= 3.5 || hasRecommendations) && creditHours >= 60 && !hasViolations;
}

int main() {
    float gpa;
    int creditHours, hasViolations, hasRecommendations;

    // Lee los valores de entrada
    scanf("%f", &gpa);
    scanf("%d", &creditHours);
    scanf("%d", &hasViolations);
    scanf("%d", &hasRecommendations);

    // Comprueba si se cumplen los requisitos
    if (checkEligibility(gpa, creditHours, hasViolations, hasRecommendations)) {
        printf("The student is eligible for the scholarship.\n");
    } else {
        printf("The student is not eligible for the scholarship.\n");
    }

    return 0;
}

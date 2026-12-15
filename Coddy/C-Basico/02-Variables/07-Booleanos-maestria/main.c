#include <stdio.h>

int main() {
    // Define las variables aquí
    int age = 65;
    int isMember = 0;

    // Crea la expresión booleana aquí
    int isEligible = age >= 65 || isMember;

    // Imprime el resultado
    printf("Eligible for discount? %d\n", isEligible);

    return 0;
}

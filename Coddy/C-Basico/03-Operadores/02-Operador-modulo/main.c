#include <stdio.h>

int main() {
    // Declara e inicializa las variables aquí
    int number = 17;
    int remainder;
    int is_even;

    // Calcula el resto
    remainder = number % 5;

    // Comprueba si el número es par o impar
    is_even = (number % 2 == 0) ? 1 : 0;

    // Imprime los resultados
    printf("Number: %d\n", number);
    printf("Remainder when divided by 5: %d\n", remainder);
    printf("%d is even? %d\n", number, is_even);

    return 0;
}

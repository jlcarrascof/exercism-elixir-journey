#include <stdio.h>

int main() {
    int first, second;

    // Obtén la entrada del usuario
    scanf("%d", &first);
    scanf("%d", &second);

    // Calcula y muestra los resultados
    printf("Remainder: %d\n", first % second);
    printf("Sum is odd: %d\n", (first + second) % 2 != 0);
    printf("First is divisible by second: %d\n", first % second == 0);

    return 0;
}

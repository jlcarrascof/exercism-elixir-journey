#include <stdio.h>

int main() {
    int num = 10;

    // 1. Suma 5 a num usando el operador += e imprime el resultado
    num += 5;
    printf("After += 5: %d\n", num);

    // 2. Resta 3 a num usando el operador -= e imprime el resultado
    num -= 3;
    printf("After -= 3: %d\n", num);

    // 3. Multiplica num por 2 usando el operador *= e imprime el resultado
    num *= 2;
    printf("After *= 2: %d\n", num);

    // 4. Divide num por 3 usando el operador /= e imprime el resultado
    num /= 3;
    printf("After /= 3: %d\n", num);

    // 5. Obtén el resto de num dividido por 4 usando el operador %= e imprime el resultado
    // ¡Recuerda usar %% en tu sentencia printf para mostrar el símbolo %!
    num %= 4;
    printf("After %%= 4: %d\n", num);

    return 0;
}

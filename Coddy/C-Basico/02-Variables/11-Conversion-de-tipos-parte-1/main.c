#include <stdio.h>

int main() {
    double result = 5.65;
    int grade;

    // Usa una conversión explícita para convertir result (double) a grade (int)
    grade = (int) result;

    printf("The grade is: %d\n", grade);

    return 0;
}

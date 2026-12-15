#include <stdio.h>

#define MAX_SCORE 100

int main() {
    // Declarar e inicializar variables
    int age = 25;
    float price = 19.99f;
    char grade = 'A';

    // Calculate discounted price
    float discounted_price = price * 0.85f;

    // Convertir a entero usando casting
    int rounded_price = (int) discounted_price;

    // Imprimir todas las variables
    printf("Age: %d\n", age);
    printf("Price: $%.2f\n", price);
    printf("Discounted Price: $%.2f\n", discounted_price);
    printf("Rounded Price: $%d\n", rounded_price);
    printf("Grade: %c\n", grade);
    printf("Max Score: %d\n", MAX_SCORE);

    return 0;
}

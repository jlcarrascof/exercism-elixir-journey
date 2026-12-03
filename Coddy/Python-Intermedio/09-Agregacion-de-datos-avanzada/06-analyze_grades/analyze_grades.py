def analyze_grades(grades):
    # Escribe el código aquí
    average = round(sum(grades.values()) / len(grades), 2)
    highest = max(grades.values())
    lowest = min(grades.values())
    top_student = max(grades, key=grades.get)
    bottom_student = min(grades, key=grades.get)
    
    return {
        'average': average,
        'highest': highest,
        'lowest': lowest,
        'top_student': top_student,
        'bottom_student': bottom_student
    }

# Prueba la función
student_grades = {'Alice': 85, 'Bob': 92, 'Charlie': 78, 'David': 95, 'Eve': 88}
result = analyze_grades(student_grades)
print(result)

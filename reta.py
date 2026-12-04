import math

a = float(input("Valor do cateto a: "))
b = float(input("Valor do cateto b: "))

hip = math.sqrt((a * a) + (b * b))
print(f"Hipotenusa: {hip:.2f}")

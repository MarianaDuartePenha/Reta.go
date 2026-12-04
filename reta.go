package main

import (
	"fmt"
	"math"
)

func main() {
	var a, b float64

	fmt.Print("Valor do cateto a: ")
	fmt.Scanln(&a)

	fmt.Print("Valor do cateto b: ")
	fmt.Scanln(&b)

	hip := math.Sqrt((a * a) + (b * b))
	fmt.Printf("Hipotenusa: %.2f\n", hip)
}

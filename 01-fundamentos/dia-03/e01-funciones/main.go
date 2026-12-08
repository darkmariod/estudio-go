// Ejemplo 01 - Funciones, parámetros por valor y retorno múltiple.
// Ejecutar desde 01-fundamentos/: go run ./dia-03/e01-funciones
package main

import "fmt"

// Los parámetros que comparten tipo se agrupan.
func add(a, b int) int {
	return a + b
}

// El parámetro es una copia: cambiarlo no afecta al original.
func double(n int) int {
	n = n * 2
	return n
}

// Retorno múltiple: área y perímetro.
func rectangle(width, height float64) (float64, float64) {
	return width * height, 2 * (width + height)
}

func main() {
	fmt.Println("2 + 3 =", add(2, 3))

	value := 10
	result := double(value)
	fmt.Println("value sigue en", value, "y result es", result)

	area, perimeter := rectangle(3, 4)
	fmt.Printf("área=%.1f perímetro=%.1f\n", area, perimeter)

	// _ descarta el valor que no se necesita.
	_, onlyPerimeter := rectangle(1, 1)
	fmt.Println("solo perímetro:", onlyPerimeter)

	// División entera y resto.
	fmt.Println("7 / 2 =", 7/2, "y 7 % 2 =", 7%2)
	fmt.Println("7.0 / 2 =", 7.0/2)
}

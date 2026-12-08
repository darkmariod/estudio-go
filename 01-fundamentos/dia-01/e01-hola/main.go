// Ejemplo 01 - El programa mínimo de Go.
// Ejecutar desde 01-fundamentos/: go run ./dia-01/e01-hola
package main

import "fmt"

func main() {
	// Println imprime y agrega un salto de línea al final.
	fmt.Println("Hola, Go")

	// Varios valores se separan con un espacio.
	fmt.Println("Día", 1, "de", 12)

	// Print no agrega salto de línea: hay que ponerlo a mano con \n.
	fmt.Print("Sin salto de línea... ")
	fmt.Print("hasta aquí\n")
}

// Ejemplo 02 - Formato con Printf y sus verbos.
// Ejecutar desde 01-fundamentos/: go run ./dia-01/e02-printf
package main

import "fmt"

func main() {
	name := "Mario"
	age := 29
	price := 12.5

	fmt.Printf("Nombre: %s\n", name)         // Mario
	fmt.Printf("Entre comillas: %q\n", name) // "Mario"
	fmt.Printf("Edad: %d años\n", age)       // 29
	fmt.Printf("Precio: %.2f\n", price)      // 12.50

	// %v sirve para cualquier valor; %T muestra el tipo.
	fmt.Printf("%v es %T\n", age, age)     // 29 es int
	fmt.Printf("%v es %T\n", price, price) // 12.5 es float64

	// Ancho fijo: el signo menos alinea a la izquierda.
	fmt.Printf("|%-10s|%10s|\n", "izq", "der")
	fmt.Printf("|%-10s|%10.2f|\n", "total", 99.5)

	// Sprintf no imprime: devuelve el texto formateado como string.
	line := fmt.Sprintf("%s tiene %d años", name, age)
	fmt.Println(line)
}

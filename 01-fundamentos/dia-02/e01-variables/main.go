// Ejemplo 01 - Variables, inferencia, valor cero y conversiones.
// Ejecutar desde 01-fundamentos/: go run ./dia-02/e01-variables
package main

import "fmt"

// A nivel de paquete solo se puede usar var, no :=.
var country = "Ecuador"

func main() {
	// Tipo explícito.
	var name string = "Mario"

	// Tipo inferido.
	var age = 29

	// Declaración corta: la forma más usada dentro de funciones.
	city := "Quito"

	// Cambiar el valor: se usa = porque la variable ya existe.
	age = 30

	fmt.Println(name, age, city, country)

	// Valor cero: sin asignar, cada tipo tiene un valor por defecto.
	var count int
	var label string
	var active bool
	fmt.Printf("count=%v label=%q active=%v\n", count, label, active)

	// Varias variables a la vez.
	width, height := 3, 4
	fmt.Println("área:", width*height)

	// Conversión explícita: int * float64 no compila sin convertir.
	qty := 3
	price := 2.5
	total := float64(qty) * price
	fmt.Printf("total=%.2f (%T)\n", total, total)
}

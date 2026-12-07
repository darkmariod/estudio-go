// Ejemplo 02 - Las cuatro formas de for, range sobre string, break y continue.
// Ejecutar desde 01-fundamentos/: go run ./dia-04/e02-bucles
package main

import "fmt"

func main() {
	// 1. for clásico: inicio; condición; paso.
	fmt.Print("clásico:")
	for i := 0; i < 3; i++ {
		fmt.Print(" ", i)
	}
	fmt.Println()

	// 2. Solo condición: el "while" de Go. Cuenta los dígitos de n.
	n := 1234
	digits := 0
	for n > 0 {
		n = n / 10
		digits++
	}
	fmt.Println("1234 tiene", digits, "dígitos")

	// 3. Infinito con break: busca la primera potencia de 2 mayor que 100.
	power := 1
	for {
		power = power * 2
		if power > 100 {
			break
		}
	}
	fmt.Println("primera potencia de 2 mayor que 100:", power)

	// 4. range sobre un entero (Go 1.22+): 0, 1, 2.
	fmt.Print("range 3:")
	for i := range 3 {
		fmt.Print(" ", i)
	}
	fmt.Println()

	// range sobre un string: índice en bytes y runa.
	for i, r := range "Peña" {
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println("<- la ñ ocupa 2 bytes")

	// continue salta los espacios; break se detiene en la B.
	fmt.Print("break/continue: ")
	for _, r := range "A1 B2" {
		if r == ' ' {
			continue
		}
		if r == 'B' {
			break
		}
		fmt.Printf("%c", r)
	}
	fmt.Println()
}

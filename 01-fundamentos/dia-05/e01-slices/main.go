// Ejemplo 01 - Arrays, slices, append, len/cap, recortes, make y copy.
// Ejecutar desde 01-fundamentos/: go run ./dia-05/e01-slices
package main

import (
	"fmt"
	"slices"
)

func main() {
	// Array: tamaño fijo, parte del tipo.
	codes := [3]string{"04", "05", "06"}
	fmt.Println("array:", codes, "len:", len(codes))

	// Slice: crece con append. append devuelve el slice nuevo.
	var prices []float64 // nil: len 0, cap 0
	fmt.Println("slice vacío:", prices, len(prices), cap(prices))
	for _, p := range []float64{10, 25.5, 4, 8} {
		prices = append(prices, p)
		fmt.Printf("append %.1f -> len=%d cap=%d\n", p, len(prices), cap(prices))
	}

	// Sumar con range.
	total := 0.0
	for _, p := range prices {
		total += p
	}
	fmt.Printf("total: %.2f\n", total)

	// Recortes: incluye "desde", excluye "hasta".
	s := []int{10, 20, 30, 40, 50}
	fmt.Println("s[1:3] =", s[1:3], "s[:2] =", s[:2], "s[3:] =", s[3:])

	// La trampa: recortar no copia.
	original := []int{1, 2, 3}
	part := original[:2]
	part[0] = 99
	fmt.Println("original después de cambiar part:", original)

	// La solución: copy a un slice nuevo creado con make.
	independent := make([]int, len(original))
	copy(independent, original)
	independent[0] = 1
	fmt.Println("original:", original, "copia:", independent)

	// Paquete slices.
	fmt.Println("¿contiene 05?", slices.Contains(codes[:], "05"))
	fmt.Println("índice de 06:", slices.Index(codes[:], "06"))
	slices.Sort(prices)
	fmt.Println("precios ordenados:", prices)
}

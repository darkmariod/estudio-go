// P02 - La trampa del array compartido.
//
//  1. Crear prices := []float64{10, 20, 30}.
//  2. Crear discounted := prices[:2] y multiplicar cada elemento de
//     discounted por 0.9 con un for clásico (discounted[i] = discounted[i] * 0.9).
//  3. Imprimir prices. Salida: [9 18 30]  <- ¡prices cambió!
//  4. Explicar aquí por qué cambió prices:
//     ...
//  5. Corregirlo: volver a crear prices, y esta vez crear discounted con
//     make([]float64, 2) y copy(discounted, prices[:2]) antes del for.
//  6. Imprimir de nuevo. Salida esperada:
//     prices: [10 20 30]
//     discounted: [9 18]
//
// Ejecutar desde 01-fundamentos/: go run ./dia-05/p02-array-compartido
package main

func main() {
	// TODO
}

// P01 - Líneas de factura con slices.
//
//  1. Declarar var subtotals []float64 (slice vacío, nil).
//  2. Con append, agregar uno por uno: 45.50, 12.00, 3.25, 100.00.
//     Después de cada append imprimir len y cap. Observar cómo crece cap.
//  3. Con for _, s := range subtotals, calcular la suma.
//  4. Calcular el IVA del 15% y el total. Imprimir:
//     Líneas: 4
//     Subtotal: 160.75
//     IVA 15%:   24.11
//     Total:    184.86
//  5. Imprimir solo las dos primeras líneas con un recorte: subtotals[:2]
//  6. Extra: repetir con make([]float64, 0, 4). ¿Cambia cap al hacer append?
//     Escribir aquí lo observado:
//     ...
//
// Ejecutar desde 01-fundamentos/: go run ./dia-05/p01-lineas-factura
package main

func main() {
	// TODO
}

// P02 - Receptor por valor vs. por puntero.
//
//  1. Definir type Product struct { Name string; Price float64 }.
//  2. Escribir dos métodos que suban el precio un 10%:
//     func (p Product) RaiseCopy()     // receptor por valor
//     func (p *Product) Raise()        // receptor por puntero
//  3. En main, crear p := Product{Name: "Teclado", Price: 40}.
//  4. Llamar p.RaiseCopy() e imprimir el precio; después p.Raise() e imprimir.
//     Salida esperada:
//     después de RaiseCopy: 40.00
//     después de Raise: 44.00
//  5. Explicar aquí, con tus palabras, por qué RaiseCopy no cambió nada:
//     ...
//  6. Escribir func applyDiscount(price *float64, percent float64) que cambie
//     el valor apuntado. Llamarla con applyDiscount(&p.Price, 50) e imprimir
//     p.Price. Salida esperada: 22.00
//
// Ejecutar desde 01-fundamentos/: go run ./dia-06/p02-valor-vs-puntero
package main

func main() {
	// TODO
}

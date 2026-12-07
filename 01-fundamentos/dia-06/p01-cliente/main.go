// P01 - Struct Customer.
//
//  1. Definir fuera de main:
//     type Customer struct {
//     IDType string // "04" RUC, "05" cédula, "06" pasaporte, "07" consumidor final
//     ID     string
//     Name   string
//     Email  string
//     }
//  2. En main, crear ana con un literal usando nombres de campos:
//     IDType "05", ID "1712345678", Name "Ana Pérez", Email "ana@example.com".
//  3. Declarar var unknown Customer (valor cero).
//  4. Imprimir los dos con %+v. Salida esperada:
//     {IDType:05 ID:1712345678 Name:Ana Pérez Email:ana@example.com}
//     {IDType: ID: Name: Email:}
//  5. Cambiar ana.Email a "ana.perez@example.com" e imprimir solo ese campo.
//  6. Agregar el método func (c Customer) Label() string que devuelva
//     "Ana Pérez (1712345678)" e imprimirlo.
//
// Ejecutar desde 01-fundamentos/: go run ./dia-06/p01-cliente
package main

func main() {
	// TODO
}

// P01 - Tipo de identificación del comprador.
//
//  1. Escribir func idTypeName(code string) string que use un switch:
//     "04" -> "RUC", "05" -> "Cédula", "06" -> "Pasaporte",
//     "07" -> "Consumidor final", cualquier otro -> "Desconocido".
//  2. Escribir func needsID(code string) bool que devuelva true para
//     "04", "05" y "06" (en un solo case) y false para el resto.
//  3. En main, recorrer los códigos "04", "05", "06", "07", "99" e imprimir:
//     04 RUC (requiere número: true)
//     05 Cédula (requiere número: true)
//     06 Pasaporte (requiere número: true)
//     07 Consumidor final (requiere número: false)
//     99 Desconocido (requiere número: false)
//
// Ejecutar desde 01-fundamentos/: go run ./dia-04/p01-tipo-identificacion
package main

func main() {
	// TODO
}

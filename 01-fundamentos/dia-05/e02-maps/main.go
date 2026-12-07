// Ejemplo 02 - Maps: crear, leer con comma-ok, borrar, recorrer y ordenar claves.
// Ejecutar desde 01-fundamentos/: go run ./dia-05/e02-maps
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	// Literal: clave string, valor int.
	stock := map[string]int{"teclado": 5, "mouse": 12}

	// Agregar, cambiar y borrar.
	stock["monitor"] = 3
	stock["teclado"] = 4
	delete(stock, "mouse")
	fmt.Println("productos:", len(stock))

	// Leer una clave que no existe devuelve el valor cero.
	fmt.Println("parlante (sin comma-ok):", stock["parlante"])

	// comma-ok: ok dice si la clave existe.
	if qty, ok := stock["parlante"]; !ok {
		fmt.Println("parlante no existe, qty =", qty)
	}
	if qty, ok := stock["monitor"]; ok {
		fmt.Println("monitor existe, qty =", qty)
	}

	// make crea un map vacío listo para escribir.
	ivaByCode := make(map[string]int)
	ivaByCode["0"] = 0
	ivaByCode["4"] = 15
	fmt.Println("tarifas:", len(ivaByCode))

	// El orden de range sobre un map es aleatorio: ejecutar varias veces.
	fmt.Print("orden aleatorio:")
	for name, qty := range stock {
		fmt.Printf(" %s=%d", name, qty)
	}
	fmt.Println()

	// Para un orden estable: ordenar las claves.
	fmt.Print("orden por clave:")
	for _, name := range slices.Sorted(maps.Keys(stock)) {
		fmt.Printf(" %s=%d", name, stock[name])
	}
	fmt.Println()

	// Contar palabras: el valor cero hace que counts[w]++ funcione sin inicializar.
	counts := make(map[string]int)
	for _, w := range []string{"iva", "total", "iva", "subtotal", "iva"} {
		counts[w]++
	}
	fmt.Println("veces que aparece iva:", counts["iva"])
}

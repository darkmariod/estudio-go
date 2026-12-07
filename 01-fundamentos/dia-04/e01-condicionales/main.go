// Ejemplo 01 - if, if con declaración corta y switch.
// Ejecutar desde 01-fundamentos/: go run ./dia-04/e01-condicionales
package main

import "fmt"

// validateRUC devuelve un error si el RUC no tiene 13 caracteres.
func validateRUC(ruc string) error {
	if len(ruc) != 13 {
		return fmt.Errorf("RUC inválido: %d caracteres", len(ruc))
	}
	return nil
}

// sizeLabel clasifica un total con if / else if / else.
func sizeLabel(total float64) string {
	if total > 100 {
		return "grande"
	} else if total > 50 {
		return "mediana"
	} else {
		return "pequeña"
	}
}

// idTypeName traduce el código de tipo de identificación del comprador.
// Varios valores pueden ir en el mismo case. No hace falta break.
func idTypeName(code string) string {
	switch code {
	case "04":
		return "RUC"
	case "05":
		return "Cédula"
	case "06":
		return "Pasaporte"
	case "07":
		return "Consumidor final"
	default:
		return "Desconocido"
	}
}

func main() {
	for _, total := range []float64{150, 75, 20} {
		fmt.Printf("%.2f -> compra %s\n", total, sizeLabel(total))
	}

	// if con declaración corta: err solo existe dentro del if/else.
	if err := validateRUC("1790012345001"); err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("RUC válido")
	}
	if err := validateRUC("123"); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("04 =", idTypeName("04"))
	fmt.Println("07 =", idTypeName("07"))
	fmt.Println("99 =", idTypeName("99"))

	// switch sin valor: una cadena de if/else if más legible.
	total := 1200.0
	switch {
	case total >= 1000:
		fmt.Println("revisar con contabilidad")
	case total > 0:
		fmt.Println("normal")
	default:
		fmt.Println("total inválido")
	}
}

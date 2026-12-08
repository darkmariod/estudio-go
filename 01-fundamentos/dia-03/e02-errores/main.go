// Ejemplo 02 - Errores como valores.
// Ejecutar desde 01-fundamentos/: go run ./dia-03/e02-errores
package main

import (
	"errors"
	"fmt"
)

// validateRUC devuelve un error si el RUC no tiene 13 caracteres.
// (La validación real del SRI es más compleja; esto es solo el patrón.)
func validateRUC(ruc string) error {
	if len(ruc) != 13 {
		return fmt.Errorf("RUC inválido: tiene %d caracteres, se esperaban 13", len(ruc))
	}
	return nil
}

func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("división entre cero")
	}
	return a / b, nil
}

func main() {
	if err := validateRUC("1790012345001"); err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("RUC válido")
	}

	if err := validateRUC("123"); err != nil {
		fmt.Println("error:", err)
	}

	result, err := safeDivide(10, 0)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(result)
}

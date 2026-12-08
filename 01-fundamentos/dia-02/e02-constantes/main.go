// Ejemplo 02 - Constantes y la imprecisión de float64.
// Ejecutar desde 01-fundamentos/: go run ./dia-02/e02-constantes
package main

import "fmt"

const AccessKeyLength = 49

const (
	EnvTest       = 1
	EnvProduction = 2
)

func main() {
	fmt.Println("La clave de acceso del SRI tiene", AccessKeyLength, "dígitos")
	fmt.Println("Ambiente de pruebas:", EnvTest, "- producción:", EnvProduction)

	// AccessKeyLength = 50 // no compila: una constante no cambia.

	// Con constantes literales, Go calcula al compilar con precisión exacta: 0.3.
	fmt.Println(0.1 + 0.2)

	// Con variables float64 el cálculo ocurre en tiempo de ejecución y aparece
	// el error de redondeo: por eso el dinero necesita otro tipo (etapa 2).
	a, b := 0.1, 0.2
	fmt.Println(a + b)
}

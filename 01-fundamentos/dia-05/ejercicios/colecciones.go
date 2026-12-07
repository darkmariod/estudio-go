// Package ejercicios contiene los ejercicios con tests del día 5.
// Reemplazar cada TODO por la implementación hasta que go test ./dia-05/... pase.
package ejercicios

// sum devuelve la suma de todos los valores. Con un slice vacío devuelve 0.
func sum(values []float64) float64 {
	// TODO
	return 0
}

// filterAbove devuelve un slice NUEVO con los valores mayores que limit,
// en el mismo orden. No debe modificar values.
func filterAbove(values []float64, limit float64) []float64 {
	// TODO
	return nil
}

// reversed devuelve un slice NUEVO con los elementos en orden inverso.
// No debe modificar s (pista: make + copy, o un for desde el final).
func reversed(s []int) []int {
	// TODO
	return nil
}

// countWords cuenta cuántas veces aparece cada palabra.
// Usar strings.Fields(text) para separar por espacios (importar "strings").
// Ejemplo: "iva total iva" -> map[iva:2 total:1]
func countWords(text string) map[string]int {
	// TODO
	return nil
}

// sortedKeys devuelve las claves del map ordenadas alfabéticamente.
// Pista: slices.Sorted(maps.Keys(m)) (importar "maps" y "slices").
func sortedKeys(m map[string]int) []string {
	// TODO
	return nil
}

package ejercicios

import (
	"maps"
	"slices"
	"testing"
)

// Tests de tabla: cada caso es una fila del slice tests.
// El for recorre las filas y t.Run da un nombre a cada caso.

func TestSum(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		want   float64
	}{
		{"vacío", []float64{}, 0},
		{"un valor", []float64{45.5}, 45.5},
		{"varios", []float64{10, 2.5, 7.5}, 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sum(tt.values); got != tt.want {
				t.Errorf("sum(%v) = %v, se esperaba %v", tt.values, got, tt.want)
			}
		})
	}
}

func TestFilterAbove(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		limit  float64
		want   []float64
	}{
		{"algunos pasan", []float64{10, 60, 45, 100}, 50, []float64{60, 100}},
		{"ninguno pasa", []float64{1, 2}, 50, []float64{}},
		{"igual al límite no pasa", []float64{50, 51}, 50, []float64{51}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := slices.Clone(tt.values)
			got := filterAbove(tt.values, tt.limit)
			// slices.Equal considera iguales nil y un slice vacío.
			if !slices.Equal(got, tt.want) {
				t.Errorf("filterAbove(%v, %v) = %v, se esperaba %v", tt.values, tt.limit, got, tt.want)
			}
			if !slices.Equal(tt.values, before) {
				t.Errorf("filterAbove modificó la entrada: %v, era %v", tt.values, before)
			}
		})
	}
}

func TestReversed(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"vacío", []int{}, []int{}},
		{"uno", []int{7}, []int{7}},
		{"varios", []int{1, 2, 3, 4}, []int{4, 3, 2, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := slices.Clone(tt.in)
			got := reversed(tt.in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("reversed(%v) = %v, se esperaba %v", tt.in, got, tt.want)
			}
			if !slices.Equal(tt.in, before) {
				t.Errorf("reversed modificó la entrada: %v, era %v", tt.in, before)
			}
		})
	}
}

func TestCountWords(t *testing.T) {
	tests := []struct {
		name string
		text string
		want map[string]int
	}{
		{"vacío", "", map[string]int{}},
		{"repetidas", "iva total iva", map[string]int{"iva": 2, "total": 1}},
		{"espacios extra", "  factura   factura ", map[string]int{"factura": 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countWords(tt.text)
			// maps.Equal considera iguales nil y un map vacío.
			if !maps.Equal(got, tt.want) {
				t.Errorf("countWords(%q) = %v, se esperaba %v", tt.text, got, tt.want)
			}
		})
	}
}

func TestSortedKeys(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]int
		want []string
	}{
		{"vacío", map[string]int{}, []string{}},
		{"varios", map[string]int{"teclado": 5, "mouse": 10, "parlante": 7}, []string{"mouse", "parlante", "teclado"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sortedKeys(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("sortedKeys(%v) = %v, se esperaba %v", tt.in, got, tt.want)
			}
		})
	}
}

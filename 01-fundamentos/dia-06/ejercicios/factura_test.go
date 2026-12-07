package ejercicios

import (
	"math"
	"testing"
)

// almostEqual compara floats con tolerancia: float64 no es exacto (día 2).
func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestLineSubtotal(t *testing.T) {
	tests := []struct {
		name string
		line Line
		want float64
	}{
		{"tres teclados", Line{Description: "Teclado", Quantity: 3, UnitPrice: 45.50}, 136.50},
		{"una unidad", Line{Description: "Mouse", Quantity: 1, UnitPrice: 12}, 12},
		{"precio cero", Line{Description: "Regalo", Quantity: 5, UnitPrice: 0}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.line.Subtotal(); !almostEqual(got, tt.want) {
				t.Errorf("%+v.Subtotal() = %v, se esperaba %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestNewInvoice(t *testing.T) {
	tests := []struct {
		name    string
		number  string
		wantErr bool
	}{
		{"válido", "001-001-000000123", false},
		{"vacío", "", true},
		{"corto", "001-001-123", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv, err := NewInvoice(tt.number)
			if tt.wantErr {
				if err == nil {
					t.Errorf("NewInvoice(%q) no devolvió error", tt.number)
				}
				if inv != nil {
					t.Errorf("NewInvoice(%q) devolvió %+v, se esperaba nil", tt.number, inv)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewInvoice(%q) devolvió error: %v", tt.number, err)
			}
			// t.Fatalf detiene el caso: así no se usa inv si es nil.
			if inv == nil {
				t.Fatalf("NewInvoice(%q) devolvió nil", tt.number)
			}
			if inv.Number != tt.number {
				t.Errorf("Number = %q, se esperaba %q", inv.Number, tt.number)
			}
		})
	}
}

func TestAddLine(t *testing.T) {
	tests := []struct {
		name      string
		line      Line
		wantErr   bool
		wantLines int
	}{
		{"línea válida", Line{Description: "Teclado", Quantity: 1, UnitPrice: 40}, false, 1},
		{"cantidad cero", Line{Description: "Teclado", Quantity: 0, UnitPrice: 40}, true, 0},
		{"precio negativo", Line{Description: "Teclado", Quantity: 1, UnitPrice: -1}, true, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := Invoice{Number: "001-001-000000123"}
			err := inv.AddLine(tt.line)
			if (err != nil) != tt.wantErr {
				t.Errorf("AddLine(%+v) error = %v, ¿se esperaba error? %v", tt.line, err, tt.wantErr)
			}
			if len(inv.Lines) != tt.wantLines {
				t.Errorf("la factura tiene %d líneas, se esperaban %d", len(inv.Lines), tt.wantLines)
			}
		})
	}
}

func TestInvoiceTotals(t *testing.T) {
	tests := []struct {
		name                     string
		lines                    []Line
		subtotal, iva, wantTotal float64
	}{
		{"sin líneas", nil, 0, 0, 0},
		{
			"dos líneas",
			[]Line{
				{Description: "Teclado", Quantity: 2, UnitPrice: 40},
				{Description: "Mouse", Quantity: 1, UnitPrice: 20},
			},
			100, 15, 115,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := Invoice{Number: "001-001-000000123", Lines: tt.lines}
			if got := inv.Subtotal(); !almostEqual(got, tt.subtotal) {
				t.Errorf("Subtotal() = %v, se esperaba %v", got, tt.subtotal)
			}
			if got := inv.IVA(); !almostEqual(got, tt.iva) {
				t.Errorf("IVA() = %v, se esperaba %v", got, tt.iva)
			}
			if got := inv.Total(); !almostEqual(got, tt.wantTotal) {
				t.Errorf("Total() = %v, se esperaba %v", got, tt.wantTotal)
			}
		})
	}
}

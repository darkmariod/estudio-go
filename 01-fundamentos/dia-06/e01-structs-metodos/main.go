// Ejemplo 01 - Structs, métodos, receptores por valor y por puntero, NewX.
// Ejecutar desde 01-fundamentos/: go run ./dia-06/e01-structs-metodos
package main

import "fmt"

const ivaPercent = 15

// Line es una línea de factura.
type Line struct {
	Description string
	Quantity    int
	UnitPrice   float64
}

// Subtotal usa receptor por valor: solo lee.
func (l Line) Subtotal() float64 {
	return float64(l.Quantity) * l.UnitPrice
}

// Invoice es una factura con varias líneas.
type Invoice struct {
	Number string
	Lines  []Line
}

// NewInvoice valida el número (001-001-000000123 tiene 17 caracteres).
func NewInvoice(number string) (*Invoice, error) {
	if len(number) != 17 {
		return nil, fmt.Errorf("número de factura inválido: %q", number)
	}
	return &Invoice{Number: number}, nil
}

// AddLine usa receptor por puntero: modifica la factura original.
func (inv *Invoice) AddLine(l Line) {
	inv.Lines = append(inv.Lines, l)
}

// Subtotal suma las líneas.
func (inv Invoice) Subtotal() float64 {
	total := 0.0
	for _, l := range inv.Lines {
		total += l.Subtotal()
	}
	return total
}

// IVA calcula el 15% del subtotal.
func (inv Invoice) IVA() float64 {
	return inv.Subtotal() * ivaPercent / 100
}

func main() {
	// Literal con nombres de campos, y valor cero.
	l := Line{Description: "Teclado", Quantity: 3, UnitPrice: 45.50}
	var empty Line
	fmt.Printf("%+v\n", l)
	fmt.Printf("valor cero: %+v\n", empty)
	fmt.Printf("subtotal de la línea: %.2f\n", l.Subtotal())

	// Constructor con validación.
	if _, err := NewInvoice("123"); err != nil {
		fmt.Println("error:", err)
	}
	inv, err := NewInvoice("001-001-000000123")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	inv.AddLine(l)
	inv.AddLine(Line{Description: "Mouse", Quantity: 2, UnitPrice: 12})
	fmt.Println("factura", inv.Number, "con", len(inv.Lines), "líneas")
	fmt.Printf("Subtotal: %7.2f\n", inv.Subtotal())
	fmt.Printf("IVA 15%%:  %7.2f\n", inv.IVA())
	fmt.Printf("Total:    %7.2f\n", inv.Subtotal()+inv.IVA())
}

// Package ejercicios contiene los ejercicios con tests del día 6.
// Los tipos ya están definidos. Reemplazar cada TODO por la implementación
// hasta que go test ./dia-06/... pase.
package ejercicios

// IVAPercent es la tarifa de IVA en porcentaje.
const IVAPercent = 15

// Line es una línea de factura.
type Line struct {
	Description string
	Quantity    int
	UnitPrice   float64
}

// Invoice es una factura.
type Invoice struct {
	Number string
	Lines  []Line
}

// Subtotal devuelve Quantity × UnitPrice.
func (l Line) Subtotal() float64 {
	// TODO
	return 0
}

// NewInvoice crea una factura vacía.
// Si number no tiene 17 caracteres (ejemplo: "001-001-000000123"),
// devuelve nil y un error. Si es válido, devuelve &Invoice{...} y nil.
func NewInvoice(number string) (*Invoice, error) {
	// TODO
	return nil, nil
}

// AddLine agrega una línea a la factura.
// Si Quantity <= 0 o UnitPrice < 0, no la agrega y devuelve un error.
// Pista: el receptor es puntero porque modifica inv.Lines.
func (inv *Invoice) AddLine(l Line) error {
	// TODO
	return nil
}

// Subtotal suma el subtotal de todas las líneas.
func (inv Invoice) Subtotal() float64 {
	// TODO
	return 0
}

// IVA devuelve el IVAPercent % del subtotal: Subtotal() * IVAPercent / 100.
func (inv Invoice) IVA() float64 {
	// TODO
	return 0
}

// Total devuelve subtotal + IVA.
func (inv Invoice) Total() float64 {
	// TODO
	return 0
}

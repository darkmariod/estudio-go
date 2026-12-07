// Ejemplo 02 - Punteros: &, *, nil, copia vs. puntero y embedding.
// Ejecutar desde 01-fundamentos/: go run ./dia-06/e02-punteros
package main

import "fmt"

type Counter struct {
	Value int
}

// IncrementCopy recibe una copia: el original no cambia.
func (c Counter) IncrementCopy() {
	c.Value++
}

// Increment recibe un puntero: cambia el original.
func (c *Counter) Increment() {
	c.Value++
}

// double recibe la dirección de un int y cambia el original.
func double(n *int) {
	*n = *n * 2
}

// Party y Customer muestran embedding.
type Party struct {
	Name string
	ID   string
}

func (p Party) Label() string {
	return p.Name + " (" + p.ID + ")"
}

type Customer struct {
	Party // incrustado: sus campos y métodos se usan como propios
	Email string
}

func main() {
	// & obtiene la dirección, * lee o cambia el valor apuntado.
	qty := 3
	p := &qty
	fmt.Printf("p es %T y apunta a %d\n", p, *p)
	*p = 10
	fmt.Println("qty ahora vale", qty)

	double(&qty)
	fmt.Println("después de double:", qty)

	// Receptor por valor vs. por puntero.
	c := Counter{}
	c.IncrementCopy()
	fmt.Println("después de IncrementCopy:", c.Value)
	c.Increment() // Go lo convierte en (&c).Increment()
	fmt.Println("después de Increment:", c.Value)

	// Valor cero de un puntero: nil. Revisar antes de usar.
	var maybe *Counter
	if maybe == nil {
		fmt.Println("maybe es nil: usar maybe.Value provocaría panic")
	}

	// Embedding: c2.Name y c2.Label() vienen de Party.
	c2 := Customer{
		Party: Party{Name: "Ana Pérez", ID: "1712345678"},
		Email: "ana@example.com",
	}
	fmt.Println(c2.Name, "-", c2.Label(), "-", c2.Email)
}

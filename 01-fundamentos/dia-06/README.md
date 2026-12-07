# Día 6 · Structs, métodos y punteros

## 1. Structs: agrupar datos

Go no tiene clases. Para agrupar datos se define un `struct`:

```go
type Line struct {
	Description string
	Quantity    int
	UnitPrice   float64
}

l := Line{Description: "Teclado", Quantity: 3, UnitPrice: 45.50}
fmt.Println(l.Description) // acceder con punto
l.Quantity = 4             // cambiar un campo
var empty Line             // valor cero: "", 0, 0
fmt.Printf("%+v\n", l)     // {Description:Teclado Quantity:4 UnitPrice:45.5}
```

Siempre escribir los nombres de los campos en el literal: `Line{"Teclado", 3, 45.5}` compila, pero se rompe si alguien agrega un campo. Un campo que empieza con **mayúscula** es visible desde otros paquetes; con minúscula, solo dentro del paquete (como `public`/`private`).

## 2. Métodos

Un método es una función con un **receptor** entre `func` y el nombre:

```go
func (l Line) Subtotal() float64 {
	return float64(l.Quantity) * l.UnitPrice
}

fmt.Println(l.Subtotal()) // 182
```

En PHP sería `$this->quantity`; en Go el receptor tiene nombre propio (`l`), normalmente una o dos letras.

## 3. Punteros: `&` y `*`

Un puntero guarda la **dirección** de un valor, no el valor.

```go
qty := 3
p := &qty        // & obtiene la dirección: p es de tipo *int
fmt.Println(*p)  // * lee el valor apuntado: 3
*p = 10          // cambia qty a través del puntero
fmt.Println(qty) // 10
```

El valor cero de un puntero es `nil`. Leer `*p` cuando `p` es `nil` provoca *panic*, por eso se revisa `if p == nil` cuando puede pasar.

Recordar el día 3: los parámetros se copian. Con un puntero, la función recibe una copia de la **dirección** y puede modificar el original.

## 4. Receptor por valor vs. por puntero

```go
type Invoice struct {
	Number string
	Lines  []Line
}

func (inv *Invoice) AddLine(l Line) { // puntero: modifica la factura original
	inv.Lines = append(inv.Lines, l)
}

func (inv Invoice) Subtotal() float64 { // valor: solo lee
	total := 0.0
	for _, l := range inv.Lines {
		total += l.Subtotal()
	}
	return total
}
```

Si `AddLine` tuviera receptor por valor, agregaría la línea a una **copia** y la factura original quedaría igual. Go convierte solo: con `inv` variable, `inv.AddLine(l)` equivale a `(&inv).AddLine(l)`.

| Usar receptor por puntero `*T` cuando | Usar receptor por valor `T` cuando |
|---|---|
| el método modifica el struct | el método solo lee |
| el struct es grande (evita copiarlo) | el struct es pequeño |
| otro método del tipo ya usa puntero (ser consistentes) | |

En la etapa 5 del SRI la factura usa receptores por puntero justamente por esto.

## 5. Constructores `NewX`

Go no tiene constructores. Por convención se escribe una función `NewX` que valida y devuelve el valor listo:

```go
func NewInvoice(number string) (*Invoice, error) {
	if len(number) != 17 { // 001-001-000000123
		return nil, fmt.Errorf("número inválido: %q", number)
	}
	return &Invoice{Number: number}, nil
}
```

Devolver `&Invoice{...}` es seguro en Go: el valor sigue vivo mientras alguien lo use.

## 6. Embedding (breve)

Un struct puede **incrustar** otro. Los campos y métodos del incrustado se usan como propios:

```go
type Party struct{ Name, ID string }
type Customer struct {
	Party        // sin nombre de campo: incrustado
	Email string
}

c := Customer{Party: Party{Name: "Ana", ID: "1712345678"}}
fmt.Println(c.Name) // igual que c.Party.Name
```

No es herencia: es composición. Se verá más con las interfaces (día 8).

## Ejemplos

```bash
go run ./dia-06/e01-structs-metodos
go run ./dia-06/e02-punteros
```

## Ejercicios

- [ ] **P01 · Cliente** (`p01-cliente/`): definir un struct, crearlo con literal y con valor cero, imprimirlo con `%+v`.
- [ ] **P02 · Valor vs. puntero** (`p02-valor-vs-puntero/`): el mismo método con los dos receptores y ver cuál modifica.
- [ ] **P03 · Constructor** (`p03-constructor/`): `NewCustomer` que valida y devuelve `(*Customer, error)`.
- [ ] **P04 · Tests** (`ejercicios/factura.go`): implementar los métodos hasta que `go test ./dia-06/...` pase.

## Videos de la tarde (15:00)

- Complemento: [Curso INTENSIVO de GO](https://www.youtube.com/watch?v=z-NtGea-378): partes de structs, métodos y punteros.
- [Tour of Go](https://go.dev/tour/): sección "More types" para punteros y structs ([inicio](https://go.dev/tour/moretypes/1)) y sección "Methods and interfaces" hasta antes de interfaces ([inicio](https://go.dev/tour/methods/1)).

## Repaso (15:45)

Sin mirar, escribir un struct con un método por valor, otro por puntero y su `NewX`.

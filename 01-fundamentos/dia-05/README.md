# Día 5 · Arrays, slices y maps

## 1. Arrays: tamaño fijo

```go
var digits [3]int          // [0 0 0]: valor cero de cada elemento
codes := [3]string{"04", "05", "06"}
fmt.Println(len(codes))    // 3
```

El tamaño es **parte del tipo**: `[3]int` y `[4]int` son tipos distintos. Casi nunca se usan directamente; se usan los slices, que están construidos sobre un array.

## 2. Slices: la "lista" de Go

```go
prices := []float64{10, 25.5, 4} // sin número entre []: es un slice
prices = append(prices, 8)       // append devuelve el slice nuevo: siempre reasignar
fmt.Println(prices[0], len(prices)) // 10 4
```

Un slice es una **ventana** sobre un array oculto. Tiene dos medidas:

- `len(s)`: cuántos elementos tiene.
- `cap(s)`: cuántos caben en el array oculto antes de que `append` tenga que crear uno más grande.

`make` crea un slice vacío con capacidad reservada: `lines := make([]string, 0, 10)`.

## 3. Recortar: `s[desde:hasta]`

```go
s := []int{10, 20, 30, 40, 50}
s[1:3] // [20 30]: incluye "desde", excluye "hasta"
s[:2]  // [10 20]
s[3:]  // [40 50]
```

## 4. La trampa: el array compartido

Recortar **no copia**. Los dos slices miran el mismo array:

```go
original := []int{1, 2, 3}
part := original[:2]
part[0] = 99
fmt.Println(original) // [99 2 3] ¡el original cambió!
```

Para una copia independiente se usa `copy` (o `slices.Clone`):

```go
independent := make([]int, len(original))
copy(independent, original) // copy(destino, origen)
```

Este error es de los más comunes en Go. El ejercicio P02 lo reproduce a propósito.

## 5. Maps: clave → valor

```go
stock := map[string]int{"teclado": 5, "mouse": 12}
stock["monitor"] = 3        // agregar o cambiar
delete(stock, "mouse")      // borrar
fmt.Println(len(stock))     // 2
```

Leer una clave que no existe **no falla**: devuelve el valor cero. Para saber si existe se usa la forma *comma-ok*:

```go
qty, ok := stock["parlante"]
if !ok {
	fmt.Println("no existe") // qty vale 0
}
```

Un map declarado con `var m map[string]int` es `nil`: se puede leer, pero escribir en él provoca *panic*. Crear siempre con `make(map[string]int)` o con un literal.

## 6. Recorrer con `range`

```go
for i, p := range prices { ... }   // índice y valor
for name, qty := range stock { ... } // clave y valor
```

El orden de un map es **aleatorio a propósito**: cambia en cada ejecución. Si se necesita orden, se ordenan las claves.

## 7. Paquetes `slices` y `maps`

```go
import (
	"maps"
	"slices"
)

slices.Contains(codes[:], "05")      // true
slices.Index(codes[:], "06")         // 2
slices.Sort(prices)                  // ordena en el mismo slice
keys := slices.Sorted(maps.Keys(stock)) // claves del map, ordenadas
```

`codes[:]` convierte el array en slice. `maps.Keys` devuelve un iterador (día 9); `slices.Sorted` lo recoge en un slice ordenado.

## Ejemplos

```bash
go run ./dia-05/e01-slices
go run ./dia-05/e02-maps
```

## Ejercicios

- [ ] **P01 · Líneas de factura** (`p01-lineas-factura/`): llenar un slice con `append`, ver `len` y `cap`, y sumar con `range`.
- [ ] **P02 · La trampa del array compartido** (`p02-array-compartido/`): reproducir el error y corregirlo con `copy`.
- [ ] **P03 · Inventario** (`p03-inventario/`): map de stock con *comma-ok*, `delete` y orden de claves.
- [ ] **P04 · Tests** (`ejercicios/colecciones.go`): implementar las funciones hasta que `go test ./dia-05/...` pase.

```bash
go test ./dia-05/...      # resumen
go test -v ./dia-05/...   # detalle de cada caso
```

## Videos de la tarde (15:00)

- Complemento: [Aprende Go - Curso de Golang desde cero](https://www.youtube.com/watch?v=L_yYVEC8GZo) (freeCodeCamp Español): partes de arrays, slices y mapas.
- makigas (adelanto del día 9, opcional): [Funciones All y Collect](https://www.makigas.es/series/nuevas-caracteristicas-de-go/funciones-all-collect), sobre los paquetes `slices` y `maps`.
- [Tour of Go](https://go.dev/tour/): sección "More types: structs, slices, and maps" ([inicio de la sección](https://go.dev/tour/moretypes/1)).

## Repaso (15:45)

Sin mirar, escribir la trampa del array compartido y su corrección con `copy`, y una lectura de map con *comma-ok*.

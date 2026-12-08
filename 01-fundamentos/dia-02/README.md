# Día 2 · Variables, tipos y constantes

## 1. Go es de tipado estático

En PHP una variable puede guardar un número y después un string. En Go **no**: cada variable tiene un tipo fijo desde que se declara, y el compilador lo revisa antes de ejecutar. Muchos errores que en PHP aparecen en producción, en Go no dejan compilar.

## 2. Tres formas de declarar

```go
var name string = "Mario" // tipo explícito y valor
var age = 29              // el tipo se infiere: int
city := "Quito"           // declaración corta: solo dentro de funciones
```

- `:=` declara **y** asigna. Para cambiar el valor después se usa `=`.
- `:=` no se puede usar fuera de una función. A nivel de paquete se usa `var`.
- Una variable declarada y no usada **no compila**. Go obliga a mantener el código limpio.

Varias a la vez:

```go
var a, b int = 1, 2
x, y := "uno", 2
```

## 3. Tipos básicos

| Tipo | Para qué | Ejemplo |
|---|---|---|
| `int` | enteros (64 bits en tu Mac) | `49` |
| `int64`, `int32`, `uint8`... | enteros con tamaño exacto | |
| `float64` | decimales | `12.5` |
| `string` | texto (inmutable, en UTF-8) | `"factura"` |
| `bool` | `true` / `false` | |
| `byte` | alias de `uint8`: un byte | |
| `rune` | alias de `int32`: un carácter Unicode | `'ñ'` |

Las comillas dobles `"..."` son strings; las simples `'...'` son runas (un carácter).

## 4. Valor cero

En Go **no existe una variable sin inicializar**. Si no se asigna valor, recibe el *valor cero* de su tipo:

| Tipo | Valor cero |
|---|---|
| números | `0` |
| `string` | `""` |
| `bool` | `false` |

No hay `null` para estos tipos: un `string` nunca es `nil`.

## 5. Conversiones explícitas

Go **no** convierte tipos solo. Sumar un `int` con un `float64` no compila:

```go
qty := 3
price := 2.5
// total := qty * price      // error: tipos distintos
total := float64(qty) * price // conversión explícita
```

## 6. Constantes

```go
const IVA = 15
const (
	Ambiente   = "pruebas"
	MaxDigitos = 49
)
```

Una constante se evalúa al compilar y no puede cambiar. Más adelante se usará `iota` para enumeraciones.

## 7. Advertencia sobre `float64` y el dinero

```go
a, b := 0.1, 0.2
fmt.Println(a + b)     // 0.30000000000000004
fmt.Println(0.1 + 0.2) // 0.3: con literales, Go calcula al compilar con precisión exacta
```

`float64` no representa todos los decimales exactos. Para el día 2 alcanza con saberlo; en la **etapa 2** del SRI se construye un decimal exacto justamente por esto.

## Ejemplos

```bash
go run ./dia-02/e01-variables
go run ./dia-02/e02-constantes
```

## Ejercicios

- [ ] **P01 · Valores cero** (`p01-valores-cero/`): declarar con `var`, sin valor, una variable de cada tipo: `int`, `float64`, `string`, `bool`, `rune`. Imprimir cada una con `%v`, `%q` (para el string) y `%T`.
- [ ] **P02 · Línea de factura** (`p02-linea-factura/`): declarar producto, cantidad (`int`), precio unitario (`float64`) y si grava IVA (`bool`). Calcular el subtotal convirtiendo la cantidad. Imprimir una línea con `Printf`.
- [ ] **P03 · IVA** (`p03-iva/`): con una constante `IVA = 15`, calcular el IVA y el total de un subtotal de `259.99`. Imprimir con 2 decimales. Probar también `a + b` con `a, b := 0.1, 0.2` y escribir en un comentario qué se observa.
- [ ] **P04 · Bytes y caracteres** (`p04-runas/`): para el string `"Peñaherrera"`, imprimir `len(s)` y `utf8.RuneCountInString(s)` (paquete `unicode/utf8`). Explicar en un comentario por qué dan números distintos.

## Repaso (15:45)

Sin mirar, escribir en un archivo nuevo las tres formas de declarar una variable y una conversión de `int` a `float64`.

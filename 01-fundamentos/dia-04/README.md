# Día 4 · `if`, `switch` y el único bucle: `for`

## 1. `if` sin paréntesis

```go
if total > 100 {
	fmt.Println("compra grande")
} else if total > 50 {
	fmt.Println("compra mediana")
} else {
	fmt.Println("compra pequeña")
}
```

- No se escriben paréntesis alrededor de la condición, pero las llaves `{}` son **obligatorias**, aunque haya una sola línea.
- La condición debe ser `bool`. En PHP `if ($n)` funciona con un número; en Go `if n` no compila: se escribe `if n != 0`.

## 2. `if` con declaración corta

Antes de la condición se puede declarar una variable que solo existe dentro del `if`/`else`:

```go
if err := validateRUC(ruc); err != nil {
	fmt.Println("error:", err)
	return
}
// aquí err ya no existe
```

Es la forma más común de revisar errores (día 3).

## 3. `switch`

```go
switch code {
case "04":
	fmt.Println("RUC")
case "05":
	fmt.Println("Cédula")
case "06", "07": // varios valores en un mismo case
	fmt.Println("Pasaporte o consumidor final")
default:
	fmt.Println("desconocido")
}
```

- **No hace falta `break`**: al terminar un `case`, el `switch` termina. (En PHP, olvidar el `break` hace que se ejecute el siguiente `case`; en Go no.)
- `switch` sin valor equivale a una cadena de `if/else if`, y se lee mejor:

```go
switch {
case total >= 1000:
	fmt.Println("revisar con contabilidad")
case total > 0:
	fmt.Println("normal")
default:
	fmt.Println("total inválido")
}
```

## 4. `for`: el único bucle

Go no tiene `while` ni `do-while`. Todo se hace con `for`, en cuatro formas:

```go
for i := 0; i < 3; i++ { // 1. clásico: inicio; condición; paso
	fmt.Println(i)
}

n := 1234
for n > 0 { // 2. solo condición: es el "while" de Go
	n = n / 10
}

for { // 3. infinito: se sale con break (o return)
	if listo() {
		break
	}
}

for i := range 3 { // 4. range sobre un entero: 0, 1, 2 (Go 1.22+)
	fmt.Println(i)
}
```

## 5. `range` sobre un string

`range` recorre un string **carácter por carácter** (runas), no byte por byte. Devuelve el índice en bytes y la runa:

```go
for i, r := range "Peña" {
	fmt.Printf("%d:%c ", i, r) // 0:P 1:e 2:ñ 4:a
}
```

El índice salta de 2 a 4 porque `ñ` ocupa 2 bytes en UTF-8 (recordar `len` y `RuneCountInString` del día 2). Si no se necesita el índice: `for _, r := range s`.

## 6. `break` y `continue`

- `break`: sale del bucle completo.
- `continue`: salta al siguiente ciclo sin ejecutar el resto del cuerpo.

```go
for _, r := range "A1 B2" {
	if r == ' ' {
		continue // ignora los espacios
	}
	if r == 'B' {
		break // se detiene al encontrar la B
	}
	fmt.Printf("%c", r) // imprime A1
}
```

Dentro de un `switch` que está dentro de un `for`, `break` sale **del switch**, no del `for`. Para ese caso existen las etiquetas (`loop:` ... `break loop`); se verán cuando hagan falta.

## Ejemplos

```bash
go run ./dia-04/e01-condicionales
go run ./dia-04/e02-bucles
```

## Ejercicios

- [ ] **P01 · Tipo de identificación** (`p01-tipo-identificacion/`): con un `switch`, traducir los códigos del SRI `04`, `05`, `06`, `07` a su nombre.
- [ ] **P02 · Tabla de IVA** (`p02-tabla-iva/`): con un `for` clásico, imprimir el IVA del 15% de los subtotales 10, 20, ..., 100.
- [ ] **P03 · Suma de dígitos** (`p03-suma-digitos/`): con un `for` de solo condición, sumar los dígitos de un número usando `% 10` y `/ 10` (día 3).
- [ ] **P04 · Recorrer un texto** (`p04-recorrer-texto/`): con `range`, contar letras de un texto saltando espacios con `continue` y detenerse en el primer dígito con `break`.

## Videos de la tarde (15:00)

- Complemento: [Aprende Go - Curso de Golang desde cero](https://www.youtube.com/watch?v=L_yYVEC8GZo) (freeCodeCamp Español): partes de condicionales y ciclos.
- [Tour of Go](https://go.dev/tour/): sección "Flow control statements: for, if, else, switch and defer" ([inicio de la sección](https://go.dev/tour/flowcontrol/1)).

## Repaso (15:45)

Sin mirar, escribir las cuatro formas del `for` y un `switch` sin valor.

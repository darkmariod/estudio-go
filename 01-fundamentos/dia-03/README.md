# Día 3 · Funciones, retorno múltiple y el primer test

## 1. Declarar una función

```go
func add(a int, b int) int {
	return a + b
}

func add2(a, b int) int { // si los parámetros comparten tipo, se escribe una vez
	return a + b
}
```

El tipo va **después** del nombre: `a int`, no `int a`. El tipo de retorno va después de los paréntesis.

## 2. Los parámetros se pasan por valor

Go **copia** el valor al llamar a la función. Si la función modifica su parámetro, el original no cambia. Para modificar el original se usan punteros (día 6).

## 3. Retorno múltiple

Una función puede devolver varios valores:

```go
func divMod(a, b int) (int, int) {
	return a / b, a % b
}

q, r := divMod(7, 2) // q=3, r=1
_, r2 := divMod(9, 4) // _ descarta un valor que no se usa
```

## 4. Errores como valores

Go **no tiene excepciones** ni `try/catch`. Una función que puede fallar devuelve un `error` como último valor, y quien la llama lo revisa:

```go
func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("división entre cero")
	}
	return a / b, nil
}

result, err := safeDivide(10, 0)
if err != nil {
	fmt.Println("falló:", err)
	return
}
fmt.Println(result)
```

`nil` significa "no hubo error". Este patrón `valor, err := ...; if err != nil` aparece en **todo** el código de Go, incluida la librería del SRI.

## 5. Operadores aritméticos

| Operador | Nota |
|---|---|
| `+ - *` | |
| `/` | entre enteros **trunca**: `7 / 2` es `3` |
| `%` | resto: `7 % 2` es `1`. Solo enteros |
| `+=`, `-=`, `++`, `--` | `i++` es una sentencia, no una expresión: `x := i++` no compila |

`n % 10` da el último dígito de `n` y `n / 10` lo quita. Con eso, más el `for` del día 4, se calcula el dígito verificador módulo 11 de la etapa 1.

## 6. El primer test

Los tests de Go viven en archivos que terminan en `_test.go`, en el mismo paquete. Una función de test empieza con `Test` y recibe `*testing.T`:

```go
func TestIsEven(t *testing.T) {
	if !isEven(4) {
		t.Errorf("isEven(4) = false, se esperaba true")
	}
}
```

No hace falta instalar PHPUnit ni nada: `go test` viene con el lenguaje.

Hoy el test ya está escrito en `ejercicios/funciones_test.go`. El flujo es:

1. Ejecutar `go test ./dia-03/...` y ver los tests **fallar** (rojo).
2. Implementar las funciones en `ejercicios/funciones.go`.
3. Ejecutar de nuevo hasta que todo pase (verde).

Leer el archivo de test: dice exactamente qué se espera de cada función.

## Ejemplos

```bash
go run ./dia-03/e01-funciones
go run ./dia-03/e02-errores
```

## Ejercicios

Todos en `ejercicios/funciones.go`:

- [ ] **P01** · `isEven(n int) bool`: si `n` es par.
- [ ] **P02** · `divMod(a, b int) (int, int)`: cociente y resto.
- [ ] **P03** · `safeDivide(a, b float64) (float64, error)`: error si `b` es cero.
- [ ] **P04** · `lastDigit(n int) int`: último dígito (`1234` → `4`).
- [ ] **P05** · `dropLastDigit(n int) int`: quitar el último dígito (`1234` → `123`).

```bash
go test ./dia-03/...      # resumen
go test -v ./dia-03/...   # detalle de cada test
```

## Repaso (15:45)

Sin mirar, escribir una función que devuelva `(int, error)` y el `if err != nil` que la usa.

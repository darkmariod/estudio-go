# Día 1 · Instalación, módulos y el primer programa

## 1. Qué es un módulo

Un **módulo** es un proyecto de Go. Lo define el archivo `go.mod`, que dice dos cosas: el nombre del módulo y la versión de Go que usa.

```
module estudio/fundamentos

go 1.27.4
```

Equivalente en Laravel: `go.mod` cumple el papel de `composer.json`. La diferencia es que Go no necesita instalar nada para la librería estándar: `fmt`, `net/http`, `encoding/xml` y `crypto` ya vienen con el lenguaje.

Se crea con:

```bash
go mod init nombre-del-modulo
```

## 2. Qué es un paquete

Cada carpeta con archivos `.go` es un **paquete**. Todos los archivos de una carpeta declaran el mismo paquete en la primera línea.

- `package main` es especial: es un programa ejecutable y necesita una función `main()`.
- Cualquier otro nombre (`package clave`, `package factura`) es una librería que otros paquetes importan.

Por eso cada ejemplo y cada ejercicio de este curso está en su propia carpeta: cada uno es un `package main` distinto.

## 3. El programa mínimo

```go
package main

import "fmt"

func main() {
	fmt.Println("Hola, Go")
}
```

- `import "fmt"`: trae el paquete de formato e impresión.
- `fmt.Println`: las funciones que empiezan con **mayúscula** son públicas (exportadas). Las que empiezan con minúscula solo se ven dentro de su paquete. No existen `public` ni `private`: lo decide la primera letra.
- Go no usa punto y coma al final de la línea.
- La llave `{` va en la misma línea que `func main()`. Si se baja a la línea siguiente, el programa no compila.

## 4. `go run` y `go build`

```bash
go run ./dia-01/e01-hola           # compila en memoria y ejecuta
go build -o hola ./dia-01/e01-hola # genera el binario "hola"
./hola                             # se ejecuta sin tener Go instalado
```

Go compila a **un solo binario** sin dependencias. No hace falta un servidor PHP ni un intérprete en la máquina de destino.

## 5. `Println` y `Printf`

`Println` imprime los valores separados por espacio y agrega un salto de línea. `Printf` usa un formato con **verbos**:

| Verbo | Qué imprime | Ejemplo |
|---|---|---|
| `%s` | string | `"Mario"` → `Mario` |
| `%q` | string entre comillas | `"Mario"` → `"Mario"` |
| `%d` | entero | `30` |
| `%f` / `%.2f` | decimal / con 2 decimales | `12.50` |
| `%v` | cualquier valor, formato por defecto | |
| `%T` | el tipo del valor | `int`, `string` |
| `%-10s` / `%10s` | string alineado a la izquierda / derecha en 10 columnas | |
| `\n` | salto de línea (`Printf` no lo agrega solo) | |

## 6. `gofmt`

En Go no se discute el estilo: `gofmt` formatea el código y todos lo usan. Usa tabulaciones para la indentación. En Neovim con gopls se aplica al guardar; si no, se ejecuta `gofmt -w .`.

## Ejemplos

```bash
go run ./dia-01/e01-hola
go run ./dia-01/e02-printf
```

Después de ejecutarlos, modificarlos: cambiar textos, probar verbos distintos, borrar el `import` y leer el error del compilador.

## Ejercicios

- [ ] **P01 · Presentación** (`p01-presentacion/`): imprimir nombre, edad, ciudad y lenguaje favorito. Una línea con `Println` y otra con `Printf` usando `%s` y `%d`.
- [ ] **P02 · Recibo** (`p02-recibo/`): imprimir el recibo que está en el comentario del archivo, con columnas alineadas usando `%-12s`, `%5d` y `%10.2f`.
- [ ] **P03 · Binario propio**: compilar `p01-presentacion` con `go build`, ejecutar el binario y anotar en el comentario de `p01-presentacion/main.go` qué tamaño tiene (`eza -l`). Borrar el binario después.
- [ ] **P04 · Módulo desde cero** (en la terminal, fuera del repositorio): crear una carpeta en `/tmp`, ejecutar `go mod init prueba`, escribir un `main.go` con un "Hola" y ejecutarlo con `go run .`. Leer el `go.mod` que se generó.

## Repaso (15:45)

Rehacer P01 en un archivo nuevo sin mirar el anterior, desde `package main` hasta el `Printf`.

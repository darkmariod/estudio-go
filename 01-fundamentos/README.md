# 01 · Fundamentos de Go

Plan día a día antes de empezar la librería del SRI. Cada día tiene su carpeta con:

- `README.md`: la explicación del tema del día. Se lee primero.
- `eXX-.../`: ejemplos resueltos. Se leen, se ejecutan y se modifican para ver qué pasa.
- `pXX-.../`: ejercicios propuestos. Se resuelven a mano en Neovim, sin copiar soluciones.

> Regla de oro: primero entender el concepto, después escribir el código.

Las carpetas de cada día se agregan a medida que se avanza: al terminar un día se pide el siguiente.

## Rutina diaria

| Hora | Actividad |
|---|---|
| 08:00 – 08:10 | Atajos de Neovim |
| 08:10 – 08:50 | Leer el `README.md` del día y ejecutar los ejemplos |
| 08:50 – 10:00 | Resolver los ejercicios `pXX` en Neovim |
| 15:00 – 15:45 | Videos del día |
| 15:45 – 16:00 | Repaso: rehacer un ejercicio de la mañana sin mirar la solución |

## Comandos

Todo se ejecuta desde la carpeta `01-fundamentos/`:

```bash
go run ./dia-01/e01-hola     # ejecutar un ejemplo o ejercicio
go test ./dia-03/...         # ejecutar los tests de un día
go vet ./...                 # revisar errores comunes
gofmt -l .                   # listar archivos sin formatear
```

## Plan

Los videos de makigas cubren los días 1 a 3, 9 y 10. Los días 4, 5, 6, 8, 9 y 11 suman la lista [Bases De Golang](https://www.youtube.com/playlist?list=PL10y6X5HHwXpVNnQGHU2Kk8ZEmds9UXWv) de Arturo Filio (de hace unos 3 años: si algo no coincide con tu versión de Go, vale el `README.md` del día). Como apoyo se usan los cursos complementarios de [videos-go.md](../videos-go.md) (no son de makigas) y el [Tour of Go](https://go.dev/tour/).

| Día | Tema | Videos | Carpeta |
|---|---|---|---|
| 1 | Instalación, módulos, `package main`, `fmt` | makigas: [Instalar Go](https://www.makigas.es/series/fundamentos-de-go/instalar-go), [Configurar Go en Linux y MacOS](https://www.makigas.es/series/fundamentos-de-go/configurar-go-en-linux-y-macos-a-mano), [Escribir el Hola Mundo](https://www.makigas.es/series/fundamentos-de-go/fundamentos-de-go-escribir-el-hola-mundo) | [`dia-01/`](dia-01/) |
| 2 | Variables, tipos, valor cero, `:=`, constantes, conversiones | makigas: [Variables con var](https://www.makigas.es/series/fundamentos-de-go/variables-con-var), [Los tipos de datos](https://www.makigas.es/series/fundamentos-de-go/los-tipos-de-datos-en-go), [Variables tipadas e inferencia](https://www.makigas.es/series/fundamentos-de-go/variables-tipadas-e-inferencia-de-tipos), [Operador :=](https://www.makigas.es/series/fundamentos-de-go/operador-y-multiples-variables), [Constantes](https://www.makigas.es/series/fundamentos-de-go/constantes) | [`dia-02/`](dia-02/) |
| 3 | Funciones, retorno múltiple, `error`, operadores, primer test | makigas: [Funciones básicas](https://www.makigas.es/series/fundamentos-de-go/funciones-basicas), [Paso de parámetros](https://www.makigas.es/series/fundamentos-de-go/paso-de-parametros-a-funciones), [Retorno de funciones](https://www.makigas.es/series/fundamentos-de-go/retorno-de-funciones), [Operadores aritméticos](https://www.makigas.es/series/fundamentos-de-go/operadores-aritmeticos) | [`dia-03/`](dia-03/) |
| 4 | `if`, `switch`, el único bucle: `for` | Arturo Filio: [If, Else y Switch](https://www.youtube.com/watch?v=cCbDdaUwXTg), [Loops](https://www.youtube.com/watch?v=dDhmXUvOgyY). Complemento: curso de freeCodeCamp Español (condicionales y ciclos) | [`dia-04/`](dia-04/) |
| 5 | Arrays, slices y maps | Arturo Filio: [Arrays y Slices](https://www.youtube.com/watch?v=KuuQyDFP1vw). Complemento: curso de freeCodeCamp Español (arrays y mapas) | [`dia-05/`](dia-05/) |
| 6 | Structs, métodos y punteros | Arturo Filio: [Structs y Maps](https://www.youtube.com/watch?v=vQ9V_pcDh2E), [Punteros](https://www.youtube.com/watch?v=_sAoeLP6lg8). Complemento: Curso intensivo de Go | [`dia-06/`](dia-06/) |
| 7 | Errores como valores y tests de tabla | [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests) (lectura) | se crea al llegar |
| 8 | Interfaces | Arturo Filio: [Interfaces](https://www.youtube.com/watch?v=oLVwS8NT5gc). Complemento: Curso intensivo de Go | se crea al llegar |
| 9 | Genéricos e iteradores | Arturo Filio: [Genéricos](https://www.youtube.com/watch?v=rJV3ErmRYCM). makigas: [Funciones iteradoras](https://www.makigas.es/series/nuevas-caracteristicas-de-go/funciones-iteradoras), [Funciones All y Collect](https://www.makigas.es/series/nuevas-caracteristicas-de-go/funciones-all-collect) | se crea al llegar |
| 10 | Paquetes, módulos y `encoding/json` | makigas: [Serializar entre Go y JSON](https://www.makigas.es/series/codificacion-de-json-en-go/como-codificar-json-en-go-con-encoding-json), [Structs y arrays a JSON](https://www.makigas.es/series/codificacion-de-json-en-go/como-convertir-structs-y-arrays-a-json) | se crea al llegar |
| 11 | Goroutines, canales y `sync` | Arturo Filio: [Waitgroups](https://www.youtube.com/watch?v=rfU64GzJ6vI), [Mutex](https://www.youtube.com/watch?v=iM4KRN1BurE), [Channels](https://www.youtube.com/watch?v=b_a-rKVqfwY). Complemento: Curso intensivo de Go | se crea al llegar |
| 12 | Repaso general y mini proyecto en consola | Repaso de los videos con más dudas | se crea al llegar |

Al terminar el día 12 se empieza la **etapa 1** de la librería del SRI (ver [README principal](../README.md#ruta-de-estudio)).

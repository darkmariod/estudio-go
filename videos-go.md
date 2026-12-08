# Videos de Go

Lista de videos para el bloque de 15:00 a 16:00. La columna "Etapa" indica qué etapa de la [ruta de estudio](README.md#ruta-de-estudio) apoya cada video.

## makigas

El canal en español [makigas](https://www.makigas.es/) tiene tres cursos de Go. Los enlaces apuntan a la página de cada episodio en makigas.es, que incluye el video y su transcripción.

Cobertura: el curso de fundamentos llega hasta funciones y operadores. makigas no tiene episodios sobre structs, slices, maps, interfaces, manejo de errores ni goroutines; para esos temas se usan los cursos de la sección siguiente.

### Fundamentos de Go (13 episodios, 1:26 h)

| # | Video | Tema | Etapa |
|---|---|---|---|
| 1 | [Instalar Go](https://www.makigas.es/series/fundamentos-de-go/instalar-go) | Instalación | Antes de la 1 |
| 2 | [Configurar Go en Windows a mano](https://www.makigas.es/series/fundamentos-de-go/configurar-go-en-windows-a-mano) | Instalación (opcional en macOS) | Antes de la 1 |
| 3 | [Configurar Go en Linux y MacOS a mano](https://www.makigas.es/series/fundamentos-de-go/configurar-go-en-linux-y-macos-a-mano) | Instalación y variables de entorno | Antes de la 1 |
| 4 | [Escribir el Hola Mundo](https://www.makigas.es/series/fundamentos-de-go/fundamentos-de-go-escribir-el-hola-mundo) | Paquetes, `main`, `go run` | 1 |
| 5 | [Variables con var](https://www.makigas.es/series/fundamentos-de-go/variables-con-var) | Variables | 1 |
| 6 | [Los tipos de datos en Go](https://www.makigas.es/series/fundamentos-de-go/los-tipos-de-datos-en-go) | Tipos básicos | 1, 2 |
| 7 | [Variables tipadas e inferencia de tipos](https://www.makigas.es/series/fundamentos-de-go/variables-tipadas-e-inferencia-de-tipos) | Tipado e inferencia | 1, 2 |
| 8 | [Operador := y múltiples variables](https://www.makigas.es/series/fundamentos-de-go/operador-y-multiples-variables) | Declaración corta | 1 |
| 9 | [Constantes](https://www.makigas.es/series/fundamentos-de-go/constantes) | Constantes | 1 |
| 10 | [Funciones básicas](https://www.makigas.es/series/fundamentos-de-go/funciones-basicas) | Funciones | 1 |
| 11 | [Paso de parámetros a funciones](https://www.makigas.es/series/fundamentos-de-go/paso-de-parametros-a-funciones) | Parámetros | 1 |
| 12 | [Retorno de funciones](https://www.makigas.es/series/fundamentos-de-go/retorno-de-funciones) | Valores de retorno (base de `valor, error`) | 1 |
| 13 | [Operadores aritméticos](https://www.makigas.es/series/fundamentos-de-go/operadores-aritmeticos) | Aritmética (módulo para el dígito verificador) | 1, 2 |

### Usar encoding/json en Go (2 episodios, 19 min)

| # | Video | Tema | Etapa |
|---|---|---|---|
| 14 | [Cómo serializar y deserializar valores entre Go y JSON](https://www.makigas.es/series/codificacion-de-json-en-go/como-codificar-json-en-go-con-encoding-json) | Serialización con `encoding/json` | 3 |
| 15 | [Cómo convertir structs y arrays a JSON](https://www.makigas.es/series/codificacion-de-json-en-go/como-convertir-structs-y-arrays-a-json) | Structs y tags (mismo modelo que `encoding/xml`) | 3 |

### Nuevas características de Go (4 episodios, 33 min)

| # | Video | Tema | Etapa |
|---|---|---|---|
| 16 | [Funciones iteradoras](https://www.makigas.es/series/nuevas-caracteristicas-de-go/funciones-iteradoras) | Iteradores con `range` | 4 |
| 17 | [Funciones All y Collect](https://www.makigas.es/series/nuevas-caracteristicas-de-go/funciones-all-collect) | Paquetes `slices` y `maps` | 4 |
| 18 | [Cómo usar pull-iterators](https://www.makigas.es/series/nuevas-caracteristicas-de-go/pull-iterators) | Iteradores avanzados | Opcional |
| 19 | [Interning en Go con unique.Make](https://www.makigas.es/series/nuevas-caracteristicas-de-go/paquete-unique) | Paquete `unique` | Opcional |

## Complemento (no es de makigas)

Para cubrir lo que falta (arrays, maps, condicionales, ciclos, structs, interfaces, concurrencia):

| Video | Tema | Etapa |
|---|---|---|
| [Aprende Go - Curso de Golang desde cero](https://www.youtube.com/watch?v=L_yYVEC8GZo) (freeCodeCamp Español, por Leonardo José Castillo Lacruz; [artículo](https://www.freecodecamp.org/espanol/news/aprende-go-curso-de-golang-desde-cero/)) | Tipos, variables, arrays, maps, condicionales, ciclos, funciones, biblioteca estándar | 1 a 5 |
| [Curso INTENSIVO de GO](https://www.youtube.com/watch?v=z-NtGea-378) | Fundamentos hasta interfaces, goroutines y canales | 4, 10 |

Para la etapa 10 (`net/http`, `context`) y las etapas 7 a 9 (criptografía) no hay videos en esta lista; la referencia es la documentación oficial y el [Tour of Go](https://go.dev/tour/).

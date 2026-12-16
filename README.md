# Estudio de Go

Inicio: 3 de diciembre de 2026.
Meta: aprender Go desde cero reconstruyendo, paso a paso, una librería real de facturación electrónica del SRI (Ecuador) y usarla en un proyecto de Laravel para Go.

Librería de referencia: [OsirisRoman/sri-ecuador-go](https://github.com/OsirisRoman/sri-ecuador-go) (licencia Apache 2.0). Si se copia código tal cual, se conserva el aviso de licencia y el archivo `NOTICE`.

## Estructura

| Carpeta | Contenido |
|---|---|
| [`00-pruebas/`](00-pruebas/) | Pruebas del entorno (autocompletado con gopls) |
| [`neovim/`](neovim/atajos.md) | Atajos de Neovim y plan de práctica |
| [`git/`](git/fundamentos.md) | Fundamentos de Git: commits, ramas, merge y conflictos, con práctica |
| [`01-fundamentos/`](01-fundamentos/) | Plan día a día de fundamentos: explicación, ejemplos y ejercicios |
| `02-sri/` | Reconstrucción de la librería, una etapa por carpeta (se crea en la etapa 1) |
| `03-laravel-sri/` | Proyecto de Laravel para Go que usa la librería (etapa 11) |
| `04-panel-admin/` | Panel de administración propio, al estilo de Filament (fase 3) |

## Calendario: 7 al 14 de diciembre de 2026

| Día | Actividad | Dónde |
|---|---|---|
| Lunes 7 | [Día 4](01-fundamentos/dia-04/): `if`, `switch` y `for` | Local |
| Martes 8 | [Día 5](01-fundamentos/dia-05/): arrays, slices y maps | Local |
| Miércoles 9 | [Día 6](01-fundamentos/dia-06/): structs, métodos y punteros | Local |
| Jueves 10 | Repaso de los días 4 a 6 y subida a GitHub | Local → GitHub |
| Viernes 11 | [Fundamentos de Git](git/fundamentos.md): commits, ramas, merge y conflictos | Carpeta de práctica aparte |
| Lunes 14 | Preparar el commit de la semana (sección 9 de la guía de Git) y subirlo | Local → GitHub |

## Regla del lenguaje

Go hasta el **15 de marzo de 2027**. Ese día se revisa con un solo criterio: ¿terminé los fundamentos y tengo algo funcionando?

- **Sí:** seguir con Go y empezar la facturación electrónica.
- **No, porque Go no me gusta:** pasar a Rust con Loco.rs.

Hasta esa fecha, cualquier lenguaje o framework nuevo se anota aquí y no se toca:

- Loco.rs (Rust, estilo Rails)

## Fase 1 · Fundamentos (días 1 a 12)

Antes de la librería se estudian los fundamentos del lenguaje, un tema por día, con ejercicios que se resuelven en Neovim. El plan y los ejercicios están en [`01-fundamentos/`](01-fundamentos/README.md) y cada día enlaza sus videos de makigas.

## Fase 2 · Ruta de estudio de la librería del SRI

Cada etapa se construye sobre la anterior. Primero se lee el archivo de la librería original, después se escribe la versión propia a mano y con tests.

| Etapa | Qué se construye | Archivos de referencia | Conceptos de Go |
|---|---|---|---|
| 1 | Clave de acceso de 49 dígitos y dígito verificador módulo 11 | `clave/clave.go` | Módulos, strings, slices, errores con `%w`, tests de tabla |
| 2 | Decimal exacto para dinero | `decimal/decimal.go` | Tipos por valor, `math/big`, por qué no usar `float64` |
| 3 | Tipos comunes y XML | `comprobante/comprobante.go` | Structs, tags `xml:"..."`, `encoding/xml` |
| 4 | Listas genéricas con XML propio | `comprobante/lista.go` | Genéricos, interfaces, `MarshalXML` |
| 5 | Factura mínima con cálculo de totales | `factura/factura.go`, `factura/calculo.go` | Métodos, receptores por puntero |
| 6 | Validación de reglas y de esquema XSD | `comprobante/validacion.go`, `esquema/esquema.go` | Errores como valores, `//go:embed` |
| 7 | Carga del certificado `.p12` | `certificado/certificado.go` | `crypto/x509`, `crypto.Signer` |
| 8 | Canonicalización de XML (C14N) | `internal/xmldom/xmldom.go` | Algoritmos, fuzz tests, paquetes `internal` |
| 9 | Firma XAdES-BES | `xades/xades.go`, `xades/verificar.go` | Criptografía RSA y SHA, base64 |
| 10 | Envío al SRI (recepción y autorización) | `ws/ws.go`, `sri.go`, `sritest/` | `net/http`, `context`, reintentos, servidor falso con `httptest` |
| 11 | Integración en Laravel para Go | Proyecto `03-laravel-sri` | Rutas, handlers y modelos que emiten facturas |

Opcional después de la etapa 11: notas de crédito, retenciones, RIDE en PDF y envío por correo.

## Fase 3 · Proyectos con Laravel Go

[Laravel Go](https://laravel.com/blog/introducing-laravel-for-go) ([repositorio](https://github.com/laravel/go)) salió en beta el 2 de diciembre de 2026. Está construido sobre `net/http` y trae rutas, middleware, sesiones, autenticación, modelos, colas, correo y helpers de testing. Es versión 0.x: puede haber cambios que rompan código antes de la 1.0. El comando de instalación se confirma en la documentación oficial al llegar a esta fase.

| Proyecto | Qué se practica |
|---|---|
| CRUD de productos y clientes | Rutas, handlers, validación, modelos y migraciones; comparar cada pieza con su equivalente en Laravel PHP |
| `03-laravel-sri` | Emitir facturas reales usando la librería propia (etapa 11) |
| `04-panel-admin` | Panel de administración al estilo de Filament: recursos, tablas, formularios y filtros definidos en Go |

Sobre el panel: Filament no existe para Go. Construir uno propio es el mejor ejercicio de diseño del plan, porque usa interfaces (cada recurso implementa `Table()` y `Form()`), genéricos (un `Resource[T]` para cualquier modelo) y `html/template` o Inertia. Referencias para leer antes de diseñar, no para copiar:

- [fastygo/panel](https://github.com/fastygo/panel): inspirado en el modelo de paneles, recursos, páginas y widgets de Filament. Está en versión 0 temprana.
- [GoAdmin](https://github.com/GoAdminGroup/go-admin): inspirado en laravel-admin.

## Horario

| Hora | Actividad |
|---|---|
| 08:00 – 08:10 | Práctica de atajos de Neovim |
| 08:10 – 10:00 | Fase 1: explicación y ejercicios del día. Fase 2: leer el archivo de referencia y escribir la versión propia con tests |
| 15:00 – 16:00 | Videos del tema del día y repaso |

## Comandos

```bash
go run .            # ejecutar el proyecto de la carpeta actual
go test ./...       # ejecutar todos los tests
go test -race ./... # tests detectando condiciones de carrera
go vet ./...        # revisar errores comunes
```

## Recursos

- [Tour of Go](https://go.dev/tour/) (hay versión en español en la misma página)
- [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests)
- [Effective Go](https://go.dev/doc/effective_go)
- [Videos de Go](videos-go.md): cursos de makigas y complementos, ordenados por etapa
- Documentación neutral de la librería: carpeta `docs/referencia/` del repositorio original

// P03 - Constructor NewCustomer.
//
//  1. Definir type Customer struct { ID string; Name string }.
//  2. Escribir func NewCustomer(id, name string) (*Customer, error):
//     - si name está vacío: devolver nil y el error "el nombre es obligatorio"
//     - si len(id) no es 10 ni 13: devolver nil y un error con fmt.Errorf
//     que incluya el id, por ejemplo: identificación inválida: "123"
//     - si todo está bien: devolver &Customer{...} y nil
//  3. En main, probar tres casos y usar if err != nil en cada uno:
//     NewCustomer("1712345678", "Ana Pérez")    -> imprimir &{ID:1712345678 Name:Ana Pérez}
//     NewCustomer("123", "Luis")                -> error: identificación inválida: "123"
//     NewCustomer("1790012345001", "")          -> error: el nombre es obligatorio
//     (pista: fmt.Printf("%+v\n", c) con c de tipo *Customer imprime &{...})
//  4. Extra: ¿qué pasa si se usa c.Name cuando c es nil? Probarlo, escribir
//     aquí el mensaje y luego borrar esa línea:
//     ...
//
// Ejecutar desde 01-fundamentos/: go run ./dia-06/p03-constructor
package main

func main() {
	// TODO
}

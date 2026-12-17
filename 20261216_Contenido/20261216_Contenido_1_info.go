/*
Video: youtube.com/shorts/2nDDbzU2RDY

Cómo producir un vector que contiene un término en específico con Go:

Podemos empezar por importar fmt, que significa formato, y strings, que significa cadena de caracteres. En la función principal, le asignamos el vector que queremos evaluar a una variable. Le asignamos el término que queremos buscar a otra variable. Creamos una variable para almacenar el nuevo vector. Recorremos el vector original por medio de un ciclo for y utilizamos la función strings.Contains en una sentencia condicional para agregar todos los elementos en el vector que contienen el término. Después imprimimos el nuevo vector.
*/

package main

import (
	"fmt"
	"strings"
)

func main() {
	vector := []string{"apple pie", "banana", "pineapple",
		"grape", "apple juice"}
	termino := "apple"

	var presente []string
	for _, elemento := range vector {
		if strings.Contains(elemento, termino) {
			presente = append(presente, elemento)
		}
	}

	fmt.Println(presente)
}

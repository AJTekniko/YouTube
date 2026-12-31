/*
Video: youtube.com/shorts/N36ncfiawGA

Cómo retornar varios valores con Go:

Podemos empezar por importar fmt, que significa formato. Creamos una función personalizada que acepta cadenas de caracteres y las retorna en un vector. En la función principal, usamos un ciclo for para imprimir los elementos del vector retornado por la función personalizada. Considere el ejemplo que ve en pantalla.
*/

package main

import (
	"fmt"
)

func frase(cadena ...string) []string {
	return cadena
}

func main() {
	for _, v := range frase("Hola", "¿Cómo estás?") {
		fmt.Println(v)
	}
}

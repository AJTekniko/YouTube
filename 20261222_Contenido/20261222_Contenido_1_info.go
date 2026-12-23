/*
Video: youtube.com/shorts/wLrZDjnDezQ

Cómo eliminar espacios con Go:

Podemos empezar por importar fmt, que significa formato, y strings, que significa cadenas de caracteres. En la función principal, le asignamos la cadena que queremos modificar a una variable. Podemos usar la función TrimLeft() de Strings para eliminar los espacios precedentes, TrimRight() para eliminar los espacios al final de la cadena, y TrimSpace() para eliminar los espacios de ambos lados. Considere los ejemplos que ve en pantalla.
*/

package main

import (
	"fmt"
	"strings"
)

func main() {
	cadena := "     Hola     "
	fmt.Println(strings.TrimLeft(cadena, " \t\n\r"))
	fmt.Println(strings.TrimRight(cadena, " \t\n\r"))
	fmt.Println(strings.TrimSpace(cadena))
}

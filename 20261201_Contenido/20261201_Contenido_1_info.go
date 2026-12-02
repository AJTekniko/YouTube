/*
Video: youtube.com/shorts/H44Dmnatu9M

Cómo determinar cuáles números de un vector son divisibles por otro número con Go:

Podemos empezar por importar fmt, que significa formato. Almacenamos el vector que queremos evaluar en una variable. Hacemos lo mismo para el divisor en otra variable. Usamos un ciclo for para recorrer y evaluar el vector. Después imprimimos cada número que es divisible.
*/

package main

import "fmt"

func main() {
    vector := []int{12, 65, 54, 39, 102, 339, 221}
    divisor := 2

    for _, num := range vector {
        if num%divisor == 0 {
            fmt.Println(num)
        }
    }
}

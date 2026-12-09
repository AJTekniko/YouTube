/*
Video: youtube.com/shorts/9NzVOhjbWHo

Cómo producir el máximo común divisor de dos números con Go:

Podemos empezar por importar fmt, que significa formato. Creamos una función personalizada que toma dos parámetros en forma de números enteros y retorna un número entero. En esa función, obtenemos el máximo común divisor usando un ciclo for y módulo. En la función principal, almacenamos los números que queremos evaluar en variables. Después llamamos la función personalizada e imprimimos el resultado. Considere el ejemplo que ve en pantalla.
*/

package main

import "fmt"

func mcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	num1, num2 := 12, 14
	fmt.Println(mcd(num1, num2))
}

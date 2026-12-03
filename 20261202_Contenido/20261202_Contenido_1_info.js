/*
Video: youtube.com/shorts/_Qo0NeMWtH8

El método splice en JavaScript:

Este método es utilizado para modificar los elementos de un vector; pueden ser eliminados, reemplazados y agregados. El primer parámetro indica dónde empezar, el segundo parámetro, que es opcional, indica cuántos elementos serán eliminados, y los parámetros que siguen, que también son opcionales, especifican los elementos que serán agregados. Considere el ejemplo que ve en pantalla.
*/

let letras = ["a", "b", "c", "d", "f"];
letras.splice(4, 1, "e");

console.log(letras);

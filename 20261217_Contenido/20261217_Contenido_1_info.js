/*
Video: youtube.com/shorts/s1xNACGX5pQ

El operador delete en JavaScript:

Este operador es utilizado para eliminar una propiedad de un objeto. Puede ser escrito en notación de punto y notación de corchetes. Considere los ejemplos que ve en pantalla.
*/

let juez = {
  nombre: "Maya",
  apellido: "Valencia"
};

console.log(juez.nombre, juez.apellido);

delete juez.nombre;
delete juez["apellido"];

console.log(juez.nombre, juez.apellido);

/*
Video: youtube.com/shorts/SbHnKDEPSjE

El operador de encadenamiento opcional en JavaScript:

Este operador es utilizado para acceder de manera segura las propiedades de un objeto y llamar métodos. Considere el ejemplo que ve en pantalla.
*/

let usuario = {
  nombre: "Juan",
  perfil: {
    email: "juan@ejemplo.com",
    direccion: {
      calle: "123 Main St",
      ciudad: "Los Angeles"
    }
  }
};

console.log(usuario.perfil?.direccion?.calle);
console.log(usuario.perfil?.telefono?.numero);

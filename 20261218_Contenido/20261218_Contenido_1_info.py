"""
Video: youtube.com/shorts/ApyzTmCCMk4

La función delattr en Python:

Esta función es utilizada para eliminar un atributo de un objeto. Considere el ejemplo que ve en pantalla.
"""

class Usuario:
    def __init__(self, nombre, contrasena):
        self.nombre = nombre
        self.contrasena = contrasena

usuario = Usuario("aj_dev", "xyz123")

delattr(usuario, "contrasena")

print(usuario.contrasena)

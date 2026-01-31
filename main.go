package main

import (
	"tls-check/Controlador"
)

func main() {
	go Controlador.LimpiarCache()
	Controlador.IniciarFront()
}

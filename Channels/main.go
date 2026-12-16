package main

import "fmt"

func main() {
	mensajes := make(chan string)

	go func() {
		mensajes <- "Ping"
	}()

	mensaje := <-mensajes
	fmt.Println(mensaje)
	// el canala se puede serrar
	go func() {
		mensajes <- "Pong"
	}()

	segundoMensaje := <-mensajes
	fmt.Println(segundoMensaje)

	// el canala se puede serrar

}

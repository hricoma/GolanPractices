package main

import (
	"fmt"
	"time"
)

func main() {
	contador1 := make(chan string)

	go func() {
		time.Sleep(2 * time.Second) // simulacion del timeout
		contador1 <- "Resultado 1"
	}()

	select {
	case resultado := <-contador1:
		fmt.Println("Recibido:", resultado)
	case <-time.After(1 * time.Second):
		fmt.Println("TimeOut")
	}

	contador2 := make(chan string)

	go func() {
		time.Sleep(2 * time.Second) // simulacion del timeout
		contador2 <- "Resultado 2"
	}()

	select {
	case resultado := <-contador2:
		fmt.Println("Recibido:", resultado)
	case <-time.After(3 * time.Second):
		fmt.Println("TimeOut")
	}
}

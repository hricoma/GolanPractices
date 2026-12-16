package main

import (
	"fmt"
	"time"
)

func main() {
	canalUno := make(chan string)
	canalDos := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		canalUno <- "Mensaje Uno"
	}()

	go func() {
		time.Sleep(1 * time.Second)
		canalDos <- "Mensaje Dos"
	}()

	for i := 0; i < 2; i++ {
		select {
		case msj1 := <-canalUno:
			fmt.Println("Canal 1", msj1)
		case msj2 := <-canalDos:
			fmt.Println("Canal 2", msj2)
		}
	}
}

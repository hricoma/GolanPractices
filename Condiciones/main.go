package main

import "fmt"

func main() {
	nombre := "Amín"
	edad := 40

	if nombre == "Amín" {
		fmt.Println("Hola, Admin")
	} else {
		fmt.Println("Hola, desconocido")
	}
	if edad >= 18 {
		fmt.Println("Ya puedes votar")
	}

	if 8%2 == 0 {
		fmt.Println("El número es par")
	} else {
		fmt.Println("El número es impar")
	}
	if numero := 1; numero < 0 {
		fmt.Println("Número negativo")
	} else if numero < 10 {
		fmt.Println("Número es de un solo dígito")
	} else {
		fmt.Println("Número mayor a nueve")
	}
}

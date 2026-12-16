package main

import "fmt"

func suma(numero1 int, numero2 int) int {
	resultado := numero1 + numero2

	fmt.Println("Suma: ", resultado)
	return resultado
}

func sumaLarga(numero1 int, numero2 int, numero3 int) int {
	return numero1 + numero2 + numero3
}

func main() {
	var numero1, numero2, numero3 int

	fmt.Println("ingresa el primer numero")
	fmt.Scanln(&numero1)
	fmt.Println("ingresa el segundo numero")
	fmt.Scanln(&numero2)
	fmt.Println("ingresa el tercer numero")
	fmt.Scanln(&numero3)

	resultado := suma(numero1, numero2)
	fmt.Println("La suma de dos numeros es: ", resultado)

	resultadoLargo := sumaLarga(numero1, numero2, numero3)
	fmt.Println("La suma de tres numeros es: ", resultadoLargo)
}

package main

import "fmt"

func main() {
	var cadena string = "Inicial"
	fmt.Println(cadena)

	var entero, entero1, entero2 = 12, 23, 45
	fmt.Println(entero, entero1, entero2)

	var boolean bool = true
	fmt.Println(boolean)

	var enteroSimple int
	fmt.Println(enteroSimple)
	enteroSimple = 10
	fmt.Println(enteroSimple)

	// Mejor practica,
	// Esto permite que Go infiera automáticamente el tipo de dato que estás asignando,
	//  simplificando aún más tu código.

	fruta := "Manzana"
	fmt.Println(fruta)
}

package main

import "fmt"

func main(){
	var arreglo [5]int
	fmt.Println("Arreglo completo:", arreglo)
	arreglo[4] = 100

	fmt.Println("Elemento en la posición cuatro:", arreglo[4])

	fmt.Println("Tamaño del arreglo:", len(arreglo))

	// Mejor forma de asignacion
	lista := [5]int{1, 2, 3, 4, 5}
	fmt.Println("Lista original:", lista)

	// los tres puntos indica que go pone el tamano automaticamente
	lista2 := [...]int{1, 2, 3, 4, 5, 6, 7, 8}
	fmt.Println("Tamaño del arreglo inferido:", len(lista2))

}
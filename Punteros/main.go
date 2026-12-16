package main

import "fmt"

func modificarArreglo(arg *[7]int) {
	(*arg)[0] = 123

}

func main() {
	numeros := [7]int{1, 2, 3, 4, 5, 6, 7}
	fmt.Println("Numeros:", numeros)

	modificarArreglo(&numeros)

	fmt.Println(numeros)
}

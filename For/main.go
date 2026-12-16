package main

import "fmt"	

func main (){
	for i := 1; i < 3; i++ {
		fmt.Println(i)
	}

	for num := 0; num <= 3; num++ {
    fmt.Println(num)
	}

	for rango := range [3]int{} {
		fmt.Println(rango)
	}

	for {
		fmt.Println("loop")
		break // Interrumpe el ciclo inmediatamente
	}

	for valor := range [6]int{} {
		if valor%2 == 0 {
			continue // Continúa al siguiente ciclo sin ejecutar el resto del código
		}
		fmt.Println(valor) // Imprime solo números impares
	}
}
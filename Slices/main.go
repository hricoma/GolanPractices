package main

import ("fmt"
"slices"
)

func main() {
	var arregloCadenas []string
	fmt.Println ("datos:", "contenido", arregloCadenas, "condicion:", arregloCadenas == nil, "longitud:", len(arregloCadenas) == 0) 
	
	// Un slice se declara usando la función make, que especifica tanto el tipo como la longitud
	arregloCadenas = make([]string, 3)
	arregloCadenas[0] = "a"
	arregloCadenas[1] = "b"
	arregloCadenas[2] = "c"

	arregloCadenas = append(arregloCadenas, "d", "e", "f", "p")
	fmt.Println ("arregloCadenas", arregloCadenas)

	segundoArreglo := []string{"g", "h", "i"}
	tercerArreglo := []string{"g", "h", "i"}

	if slices.Equal(segundoArreglo, tercerArreglo) {
		fmt.Println("Arreglos son iguales")
	}
}
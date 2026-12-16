package main

import (
	"fmt"
	"maps"
)

func main() {

	mapa := make(map[string]int)

	mapa["Admin"] = 4
	mapa["Rico"] = 8

	fmt.Println("Mapa:", mapa)

	version1 := mapa["Rico"]

	fmt.Println("version1:", version1)
	version2 := mapa["Admin"]

	fmt.Println("version2:", version2)

	_, dato := mapa["Admin"]
	fmt.Println("Dato:", dato)

	nuevoMapaUno := map[string]int{"Miranda": 7, "Espinoza": 8}
	nuevoMapaDos := map[string]int{"Miranda": 7, "Espinoza": 8}

	if maps.Equal(nuevoMapaUno, nuevoMapaDos) {
		fmt.Println("Los mapas son iguales")
	}

}

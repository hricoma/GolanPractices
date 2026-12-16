package main

import "fmt"

func valoresMultiples(nombre1, nombre2, apellido string) (map[string]string, map[string]string) {
	mapa1 := make(map[string]string)
	mapa2 := make(map[string]string)

	mapa1[nombre1] = apellido
	mapa2[nombre2] = apellido

	return mapa1, mapa2
}

func main() {
	nombre1 := "Admin"
	nombre2 := "Miranda"
	apellido := "jajajajaj"

	mapaPrincipal, mapaSecundario := valoresMultiples(nombre1, nombre2, apellido)

	fmt.Println("Mapa con el primer nombre: ", mapaPrincipal)
	fmt.Println("Mapa con el segundo nombre: ", mapaSecundario)

	_, mapaSegundoNombre := valoresMultiples("Amin", "Miranda", "Espinoza")
	fmt.Println(mapaSegundoNombre)
}

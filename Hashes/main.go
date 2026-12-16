package main

import (
	"crypto/sha256"
	"fmt"
)

func main() {

	cadenaBase := "Admin Esponoza"
	hash := sha256.New()
	hash.Write([]byte(cadenaBase))

	arregloHast := hash.Sum(nil)
	fmt.Println(cadenaBase)
	fmt.Printf("%x\n", arregloHast)

}

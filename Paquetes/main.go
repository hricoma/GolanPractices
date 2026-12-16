package main

import (
	"fmt"
	"os"
)

func main() {
	envVar := os.Getenv("HOME")
	if envVar == "" {
		fmt.Println("Home environment variable is not set")
	} else {
		fmt.Printf("Home environment variable: %s\n", envVar)
	}
}

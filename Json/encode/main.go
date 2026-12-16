package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

func main() {
	person := Person{
		Name:  "Admin espinoza",
		Age:   44,
		Email: "fjadlfjas@gmail.com",
	}

	jsonData, err := json.Marshal(person)
	if err != nil {
		fmt.Println("Error enconding JSON:", err)
		return
	}

	fmt.Println("Tu archico JSON es:", string(jsonData))
}

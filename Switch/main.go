package main	

import ("fmt"
"time")

func main(){
	var I int = 3
	switch I {
	case 1:
		fmt.Println("uno")
	case 2:
		fmt.Println("dos")
	case 3:
		fmt.Println("tres")
	}

	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("A descansar")
	default:
		fmt.Println("Toca grabar más cursos en Platzi")
	}

	tiempo := time.Now()
	switch {
	case tiempo.Hour() < 12:
		fmt.Println("Debes decir buenos días")
	default:
		fmt.Println("Debes decir buenas tardes")
	}


	// ################
	hoy := time.Now().Weekday()
	var diaEnEspanol string

	switch hoy {
	case time.Monday:
		diaEnEspanol = "Lunes"
	case time.Tuesday:
		diaEnEspanol = "Martes"
	case time.Wednesday:
		diaEnEspanol = "Miércoles"
	case time.Thursday:
		diaEnEspanol = "Jueves"
	case time.Friday:
		diaEnEspanol = "Viernes"
	case time.Saturday:
		diaEnEspanol = "Sábado"
	case time.Sunday:
		diaEnEspanol = "Domingo"
	}

	fmt.Println("Hoy es:", diaEnEspanol)
	// ################
}
package main

import "fmt"

// enumerador en go
type ServerState int

const (
	StateIdle ServerState = iota
	StateConnected
	StateError
	StateRetrying
)

var stateName = map[ServerState]string{
	StateIdle:      "idle",
	StateConnected: "connected",
	StateError:     "error",
	StateRetrying:  "retrying",
}

func (estadoServidor ServerState) string() string {
	return stateName[estadoServidor]
}

func main() {
	redServidor := verificacionDeRed(StateRetrying)
	fmt.Println("Estado del servidor", redServidor)
}

func verificacionDeRed(servidor ServerState) ServerState {
	switch servidor {
	case StateIdle:
		return StateConnected
	case StateConnected, StateRetrying:
		return StateIdle
	case StateError:
		return StateError
	default:
		panic(fmt.Errorf("Estado desconocido: %s", servidor))
	}
}

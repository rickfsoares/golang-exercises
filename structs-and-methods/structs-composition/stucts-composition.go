package main

import "fmt"

type Motor struct {
	Ligado bool;
	Potencia int;
}

func (m *Motor) Ligar() {
	m.Ligado = true
}

type Caminhao struct {
	Motor;
	CargaMax float64;
}

func main() {
	bala := Caminhao{Motor{false, 1000}, 500.0}
	fmt.Printf("ligado: %t \n", bala.Ligado)

	bala.Ligar()

	fmt.Printf("ligado: %t \n", bala.Ligado)

}

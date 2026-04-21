package main

import "fmt"

func main() {
	semana := []string{"Segunda-Feira", "Terça-Feira", "Quarta-Feira", "Quinta-Feira", "Sexta-Feira", "Sábado", "Domingo"}

	diasUteis := semana[0:5]
	fimDeSemana := semana[5:]

	fmt.Println(diasUteis)
	fmt.Println(fimDeSemana)

	diasUteis[0] = "segunda"
	fmt.Println(semana)
}

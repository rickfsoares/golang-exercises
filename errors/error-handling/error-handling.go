package main

import (
	"errors"
	"fmt"
	"log"
)

func transferir(valor float64, saldo float64) (float64, error) {
	if valor > saldo {
		return saldo, errors.New("Saldo insufiente")
	}

	if valor < 0 {
		return 0, fmt.Errorf("valor inválido: %f", valor)
	}

	novoSaldo := saldo - valor

	return novoSaldo, nil
}

func main() {

	log.SetPrefix("Saldo: ")
	log.SetFlags(0)

	saldo, err := transferir(100, 70)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Novo saldo de %f", saldo)
}

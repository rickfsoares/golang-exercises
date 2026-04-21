package main

import (
	"errors"
	"fmt"
	"log"
)

func LerArquivo() error {
	return errors.New("disco não encontrado")
}

func CarregarConfiguracao() error {
	err := LerArquivo()

	return fmt.Errorf("falha ao carregar config: %w", err)
}

func main() {
	log.Fatal(CarregarConfiguracao())
}

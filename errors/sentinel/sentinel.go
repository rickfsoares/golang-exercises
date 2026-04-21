package main

import (
	"errors"
	"fmt"
)

var ErrAcessoNegado = errors.New("Acesso Negado")

func Autenticar(usuario, senha string) error {
	if senha == "1234" {
		return nil
	}

	return ErrAcessoNegado
}

func main() {
	err := Autenticar("Bilbo", "1234")
	if errors.Is(err, ErrAcessoNegado) {
		fmt.Print(err)
	}
}

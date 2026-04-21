package main

import "fmt"

type ErroValidacao struct {
	Campo string
	Mensagem string
}

func (e ErroValidacao) Error() string {
	return fmt.Sprintf("Erro campo %s: %s", e.Campo, e.Mensagem)
}

func ValidarFormulario(nome string) error {
	if nome == "" {
		return ErroValidacao{Campo: nome, Mensagem: "Campo vazio"}
	}

	return nil
}

func main() {
	err := ValidarFormulario("")
	if err != nil {
		if e, ok := err.(ErroValidacao); ok {
			fmt.Println("O campo com foi :", e.Campo)
		} else {
			fmt.Println("Erro generico: ", err)
		}
	}
}

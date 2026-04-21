package main

import "fmt"

type Usuario struct {
	Nome  string
	Idade int
	Email string
}

func (u Usuario) saudar() {
	fmt.Printf("Olá, meu nome é %s, e tenho %d anos", u.Nome, u.Idade)
}

func (u Usuario) verificarMaiorIdade() bool {
	if u.Idade >= 18 {
		return true
	}

	return false
}

func main() {
	user1 := Usuario{"Bilbo", 40, "bilbobaggins@terramedia.com"}
	user2 := Usuario{"Frodo", 10, "frodo@terramedia.com"}

	user1.saudar()
	user2.saudar()

	if user1.verificarMaiorIdade() {
		fmt.Printf("Usuário %s, possui maior idade", user1.Email)
	}
	if user2.verificarMaiorIdade() {
		fmt.Printf("Usuário %s, possui maior idade", user2.Email)
	}
}

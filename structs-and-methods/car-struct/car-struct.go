package main

import "fmt"

type Carro struct {
	Modelo      string
	Combustivel int
}

func (c Carro) exibirPainel() {
	fmt.Printf("modelo: %s - combustivel: %d", c.Modelo, c.Combustivel)
}

func (c *Carro) abastecer(valor int) {
	c.Combustivel += valor
}

func main() {
	celta := Carro {"celta", 10}

	celta.exibirPainel()

	celta.abastecer(80)

	celta.exibirPainel()
}

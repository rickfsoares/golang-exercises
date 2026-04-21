package main

import "fmt"

type Conta struct {
	Titular string;
	Saldo float64;
}

func (c Conta) exibirSaldo() {
	fmt.Printf("Saldo da conta: %f \n", c.Saldo)
}

func (c *Conta) depositar(valor float64) {
	c.Saldo += valor
}

func (c *Conta) sacar(valor float64) {
	c.Saldo -= valor
}


func main() {
	novaConta := Conta{"Bilbo", 500.0}

	novaConta.exibirSaldo()

	novaConta.sacar(120)
	novaConta.exibirSaldo()

	novaConta.depositar(10000)
	novaConta.exibirSaldo()
}

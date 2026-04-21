package main

import "fmt"

func push(pilha []string, item string) []string {
	return append(pilha, item)
}

func pop(pilha []string) ([]string, string) {
	index := len(pilha) - 1
	lastItem := pilha[index]

	return pilha[:index], lastItem
}

func main() {
	pilha := make([]string, 0)
	pilha = push(pilha, "Sociedade do Anel")
	pilha = push(pilha, "As Duas Torres")
	pilha = push(pilha, "Retorno do Rei")
	fmt.Println("stack: ", pilha)

	pilha, lastItem := pop(pilha)
	fmt.Println("stack - lastItem: ", pilha, lastItem)

	pilha, lastItem = pop(pilha)
	fmt.Println("stack - lastItem: ", pilha, lastItem)
}

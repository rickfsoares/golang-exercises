package main

import "fmt"

func main() {
	numeros := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	pares := make([]int, 0, len(numeros))

	for _, numero := range numeros {
		if numero%2 == 0 {
			pares = append(pares, numero)
			fmt.Printf("valor: %d - len: %d - cap: %d \n", numero, len(pares), cap(pares))
		}
	}
}

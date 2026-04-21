package main

import "fmt"

func main() {
	entrada := []string{"maçã", "banana", "maçã", "laranja", "banana", "maçã"}

	estoque := make(map[string]int)

	for _, fruta := range entrada {
		estoque[fruta]++
	}

	var critico []string

	for fruta, quantidade := range estoque {
		if quantidade < 2 {
			critico = append(critico, fruta)
		}
	}

	for _, fruta := range critico {
		fmt.Println(fruta)
	}
}

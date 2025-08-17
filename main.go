package main

import (
	"desafio-codecon/repository"
	"fmt"
)

func main() {
	superusers := repository.TeamInsights("usuarios.json")
	fmt.Println(superusers)
}

package main

import (
	"fmt"
)

func main() {

	var answer string = "Левее"

	if answer == "Налево" || answer == "Левее" {
		fmt.Println("Нормальные пацаны налево не ходят.")
	} else if answer == "Ладно" {
		fmt.Println("Да в прицнипе похуй мне")
	} else {
		fmt.Println("Иди куда хочешь")
	}
}

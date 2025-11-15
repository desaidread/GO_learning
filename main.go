package main

import (
	"fmt"
)

func main() {

	var testedYear int = 2100

	fmt.Printf("Проверка года на високосность %v\n", testedYear)

	if testedYear%400 == 0 || (testedYear%4 == 0 && testedYear%100 != 0) {
		fmt.Printf("Год %v является високосным", testedYear)
	} else {
		fmt.Printf("Год %v не високосный", testedYear)
	}
}

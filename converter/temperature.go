package converter

import (
	"fmt"
	"time"
)

func СelciusToFarenheit() {

	var a float64
	fmt.Printf("\aВведите температру в цельсиях: ")
	fmt.Scan(&a)

	fmt.Printf("\n Температура в фаренгейтах будет: %v\n", a*9/5+32)
}

func FeranheitToCelcius() {
	var a float64
	fmt.Printf("\n\aВведите температру в фаренгейтах: ")
	fmt.Scan(&a)

	fmt.Printf("\nТемпература в цельсиях будет: %v\n", (a-32)*5/9)
}

func Dos() {
	for {
		fmt.Println("\a")
		time.Sleep(1 * time.Second)
	}
}

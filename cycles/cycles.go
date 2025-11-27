package cycles

import (
	"fmt"
	"time"
)

func SimpleCycle() {

	var a int

	fmt.Scan(&a)

	for i := 0; i < a; i++ {
		fmt.Printf("Число %v все еще больше %v \n", a, i)
		time.Sleep(500 * time.Millisecond)
	}

}

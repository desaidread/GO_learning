package main

import (
	"context"
	"fmt"
	"sync"
	"time"
	"weather/sensors"
)

func main() {
	tempContext, tempCancel := context.WithCancel(context.Background())
	mtx := sync.Mutex{}
	go func() {
		time.Sleep(10 * time.Second)
		tempCancel()
	}()
	tempChan := sensors.TSensorPool(tempContext, 6)

	wg := sync.WaitGroup{}

	tempData := make([]int, 0, 10)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := range tempChan {
			mtx.Lock()
			tempData = append(tempData, v)
			mtx.Unlock()
		}
	}()

	wg.Wait()

	fmt.Printf("%v", tempData)

}

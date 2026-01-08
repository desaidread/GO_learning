package sensors

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type coordinates struct {
	lat float32
	lon float32
}

func tempSensor(ctx context.Context,
	tempChan chan<- int,
	wg *sync.WaitGroup,
	n int,
	position coordinates,

) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Датчик", n, "отключенн")
			return
		default:
			temperature := rand.Intn(30)
			fmt.Println("Температура с датчика:", n, "с координатами:", position.lat, position.lon, "в данный момент:", temperature)
			tempChan <- temperature
			time.Sleep(1 * time.Second)
		}
	}
}

func TSensorPool(ctx context.Context, sensorAmmount int) <-chan int {
	tempChan := make(chan int)

	wg := &sync.WaitGroup{}

	for i := 0; i < sensorAmmount; i++ {
		wg.Add(1)
		go tempSensor(ctx, tempChan, wg, i, sensorCoord())
	}

	go func() {
		wg.Wait()
		close(tempChan)
		fmt.Println("Сенсоры отключены канал закрыт")
	}()

	return tempChan
}

func sensorCoord() coordinates {
	temp := coordinates{
		lat: (rand.Float32() * 180) - 90,
		lon: rand.Float32() * 180,
	}
	return temp
}

func pressureSensor(ctx context.Context, pressureChan chan int, wg sync.WaitGroup, n int, position coordinates) {

}

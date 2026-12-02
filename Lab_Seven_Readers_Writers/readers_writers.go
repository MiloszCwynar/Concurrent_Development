package main

import (
	"fmt"
	"sync"
	"time"
)

type sharedData struct {
	mu    sync.RWMutex
	value int
}

func reader(id int, data *sharedData, wg *sync.WaitGroup) {
	defer wg.Done()

	for read := 1; read <= 3; read++ {
		data.mu.RLock()
		value := data.value
		data.mu.RUnlock()

		fmt.Printf("Reader %d read value %d\n", id, value)
		time.Sleep(100 * time.Millisecond)
	}
}

func writer(id int, data *sharedData, wg *sync.WaitGroup) {
	defer wg.Done()

	for write := 1; write <= 3; write++ {
		data.mu.Lock()
		data.value++
		value := data.value
		data.mu.Unlock()

		fmt.Printf("Writer %d wrote value %d\n", id, value)
		time.Sleep(150 * time.Millisecond)
	}
}

func main() {
	data := &sharedData{}
	var wg sync.WaitGroup

	const readers = 3
	const writers = 2
	wg.Add(readers + writers)

	for id := 1; id <= readers; id++ {
		go reader(id, data, &wg)
	}

	for id := 1; id <= writers; id++ {
		go writer(id, data, &wg)
	}

	wg.Wait()
	fmt.Printf("Final value: %d\n", data.value)
}

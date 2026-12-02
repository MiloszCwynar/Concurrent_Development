package main

import (
	"fmt"
	"sync"
)

const (
	jobCount      = 10
	consumerCount = 2
)

func producer(jobs chan<- int) {
	defer close(jobs)

	for job := 1; job <= jobCount; job++ {
		fmt.Printf("Produced %d\n", job)
		jobs <- job
	}
}

func consumer(id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		fmt.Printf("Consumer %d processed %d\n", id, job)
	}
}

func main() {
	jobs := make(chan int, 3)

	var wg sync.WaitGroup
	wg.Add(consumerCount)

	for id := 1; id <= consumerCount; id++ {
		go consumer(id, jobs, &wg)
	}

	go producer(jobs)
	wg.Wait()

	fmt.Println("All jobs were processed.")
}

package main

import (
	"fmt"
	"sync"
	"time"
)

// Semaphore limits the number of goroutines that may hold a token at once.
type Semaphore struct {
	tokens chan struct{}
}

// NewSemaphore creates a semaphore with the supplied maximum number of tokens.
func NewSemaphore(limit int) *Semaphore {
	return &Semaphore{tokens: make(chan struct{}, limit)}
}

// Acquire takes one token, blocking until one is available.
func (s *Semaphore) Acquire() {
	s.tokens <- struct{}{}
}

// Release returns one token to the semaphore.
func (s *Semaphore) Release() {
	<-s.tokens
}

func main() {
	maxGoroutines := 5
	semaphore := NewSemaphore(maxGoroutines)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			semaphore.Acquire()
			defer semaphore.Release()

			//simulate a task
			fmt.Printf("running task %d\n", i)
			time.Sleep(2 * time.Second)
		}(i)
	}
	wg.Wait()
}

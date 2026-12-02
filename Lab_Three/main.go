package main

import (
	"fmt"
	"sync"
)

const cutoff = 25

func fib(n int) int {
	if n < 2 {
		return 1
	}
	return fib(n-1) + fib(n-2)
}

func parFib(n int) int {
	if n < cutoff {
		return fib(n)
	}

	var wg sync.WaitGroup
	var a int

	wg.Add(1)
	go func() {
		defer wg.Done()
		a = parFib(n - 1)
	}()

	b := parFib(n - 2)
	wg.Wait()
	return a + b
}

func main() {
	for i := 0; i < 10; i++ {
		seq := fib(i * 5)
		par := parFib(i * 5)
		fmt.Println(seq, "---", par)
	}
}

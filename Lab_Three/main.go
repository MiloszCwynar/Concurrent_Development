package main

import (
	"fmt"
	"sync"
)

func fib(N int) int {
	if N < 2 {
		return 1
	} else {
		return fib(N-1) + fib(N-2)
	}
}

func parFib(N int) int {
	var wg sync.WaitGroup
	var A, B int
	wg.Add(2)
	if N < 2 {
		return 1
	} else {
		go func(N int, Ans *int) {
			defer wg.Done()
			*Ans = parFib(N - 1)
		}(N, &A)
		go func(N int, Ans *int) {
			defer wg.Done()
			*Ans = parFib(N - 2)
		}(N, &B)
		wg.Wait()
		return A + B
	}
}

func main() {
	for i := 0; i < 10; i++ {
		Seq := fib(i * 5)
		par := parFib(i * 5)
		fmt.Println(Seq, "---", par)
	}
}

package main

import (
	"fmt"
	"sync"
	"time"
)

//TODO: Check the goDoc output

// Barrier Abstract Data Type
type barrier struct {
	//Lock for accessing data
	theLock sync.Mutex
	//Total number of threads barrier waits for
	total int
	//count of number of threads that have arrived at barrier
	arrived int
	//Channel used in place of semaphore
	theChan chan struct{}
}

// Create a barrier with a fixed total thread count
// Channel is buffered so that it is non blocking when sending data thrrough it
// It will block on receive is no data is present in the channel
func (b *barrier) Create(threadTotal int) {
	b.arrived = 0
	b.total = threadTotal
	b.theChan = make(chan struct{}, threadTotal)
}

//TODO: Make this a reusable barrier

// This waits for b.total threads to arrive before unblocking
func (b *barrier) Wait() {
	b.theLock.Lock()
	b.arrived++
	//has everyone arrived? If so start unblocking
	if b.arrived == b.total {
		b.theLock.Unlock()
		b.theChan <- struct{}{}
	} else {
		b.theLock.Unlock()
		//this blocks until someone puts something into the channel
		<-b.theChan
		//once we are unblocked send data into the channel to unblock the next fellow
		b.theChan <- struct{}{}
	}
	b.theLock.Lock()
	b.arrived--
	//If we are last then pull out the last piece of data waiting in the channel
	if b.arrived == 0 {
		<-b.theChan
	}
	//never forget to unlock. If we did this right then previous if statement
	//never blocks! (make sure this is true)
	b.theLock.Unlock()
}

// Place a barrier in this function --use Mutex's and Semaphores
func doStuff(goNum int, wg *sync.WaitGroup, theFence *barrier) bool {
	time.Sleep(time.Second)
	fmt.Println("Part A", goNum)
	//we wait here until everyone has completed part A
	theFence.Wait()
	fmt.Println("PartB", goNum)
	wg.Done()
	return true
}

// simple demo of a barrier ADT in operation
func main() {
	totalRoutines := 10
	theBarrier := barrier{theLock: sync.Mutex{}}
	theBarrier.Create(totalRoutines)
	var wg sync.WaitGroup
	wg.Add(totalRoutines)
	//create the go routines
	for i := range totalRoutines { //create the go Routines here
		go doStuff(i, &wg, &theBarrier)
	}
	wg.Wait() //wait for everyone to finish before exiting
	fmt.Println("Done")
}

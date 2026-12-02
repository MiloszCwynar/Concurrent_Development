//Barrier.go Template Code
//Copyright (C) 2024 Dr. Joseph Kehoe

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

//--------------------------------------------
// Author: Milosz Cwynar
// Created on 2/12/2026
// Modified by: Milosz Cwynar
// Description:
// A simple barrier implemented using mutex and unbuffered channel
// Issues:
//--------------------------------------------

package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

type Barrier struct {
	lock    sync.Mutex
	total   int
	arrived int
	enter   chan bool
	exit    chan bool
}

func NewBarrier(total int) *Barrier {
	return &Barrier{
		total: total,
		enter: make(chan bool),
		exit:  make(chan bool),
	}
}

func (b *Barrier) Wait() {
	b.lock.Lock()
	b.arrived++
	if b.arrived == b.total {
		b.lock.Unlock()
		for range b.total - 1 {
			b.enter <- true
		}
	} else {
		b.lock.Unlock()
		<-b.enter
	}

	b.lock.Lock()
	b.arrived--
	if b.arrived == 0 {
		b.lock.Unlock()
		for range b.total - 1 {
			b.exit <- true
		}
	} else {
		b.lock.Unlock()
		<-b.exit
	}
}

const (
	totalRoutines = 10
	numRounds     = 2
	maxJitter     = 400 * time.Millisecond
)

func doStuff(goNum int, b *Barrier, wg *sync.WaitGroup) {
	defer wg.Done()
	for round := 1; round <= numRounds; round++ {
		time.Sleep(rand.N(maxJitter))
		fmt.Printf("Round %d, Part A: goroutine %d\n", round, goNum)
		b.Wait() // everyone has finished Part A
		fmt.Printf("Round %d, Part B: goroutine %d\n", round, goNum)
		b.Wait() // everyone has finished Part B
	}
} //end-doStuff

func main() {
	var wg sync.WaitGroup
	wg.Add(totalRoutines)
	barrier := NewBarrier(totalRoutines)
	for i := range totalRoutines { //create the go Routines here
		go doStuff(i, barrier, &wg)
	}
	wg.Wait()
}

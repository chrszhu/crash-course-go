package concurrency

import (
	"fmt"
	"sync"
	"time"
)

// Run demonstrates goroutines, channels, and WaitGroup.
func Run() {
	// Simple goroutine
	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(100 * time.Millisecond)
		fmt.Println("hello from goroutine")
	}()
	wg.Wait()

	// Channels example: producer/consumer
	ch := make(chan int)
	go producer(ch)
	for v := range ch {
		fmt.Println("received:", v)
	}
}

func producer(ch chan<- int) {
	for i := 0; i < 3; i++ {
		ch <- i
	}
	close(ch)
}

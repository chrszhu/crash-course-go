package concurrency

import (
	"testing"
	"time"
)

func TestProducerConsumer(t *testing.T) {
	ch := make(chan int)
	go producer(ch)

	count := 0
	for range ch {
		count++
	}
	if count != 3 {
		t.Fatalf("expected 3 items, got %d", count)
	}
}

func TestGoroutineTiming(t *testing.T) {
	// ensure goroutine runs and prints within a timeout
	done := make(chan struct{})
	go func() {
		Run()
		close(done)
	}()

	select {
	case <-done:
		// OK
	case <-time.After(1 * time.Second):
		t.Fatal("goroutine example timed out")
	}
}

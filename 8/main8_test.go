package customwg

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestCustomWaitGroupBasic(t *testing.T) {
	wg := NewCustomWaitGroup()
	workers := 5
	var executedCount int32

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond)
			atomic.AddInt32(&executedCount, 1)
		}()
	}

	wg.Wait()

	if atomic.LoadInt32(&executedCount) != int32(workers) {
		t.Errorf("Expected %d, but got %d", workers, executedCount)
	}
}

func TestCustomWaitGroupZeroCount(t *testing.T) {
	wg := NewCustomWaitGroup()
	done := make(chan struct{})

	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Wait() blocked with 0 counter")
	}
}

func TestCustomWaitGroupMultipleWaiters(t *testing.T) {
	wg := NewCustomWaitGroup()
	wg.Add(1)

	waiters := 3
	waitersDone := make(chan struct{}, waiters)

	for i := 0; i < waiters; i++ {
		go func() {
			wg.Wait()
			waitersDone <- struct{}{}
		}()
	}

	time.Sleep(20 * time.Millisecond)
	wg.Done()

	for i := 0; i < waiters; i++ {
		select {
		case <-waitersDone:
		case <-time.After(100 * time.Millisecond):
			t.Fatal("Not all goroutines done")
		}
	}
}

func TestCustomWaitGroupPanicOnNegativeCounter(t *testing.T) {
	wg := NewCustomWaitGroup()

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Got negative counter")
		}
	}()

	wg.Done()
}

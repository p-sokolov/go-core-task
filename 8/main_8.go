package customwg

import (
	"sync/atomic"
)

type CustomWaitGroup struct {
	counter int32
	done    chan struct{}
}

func NewCustomWaitGroup() *CustomWaitGroup {
	return &CustomWaitGroup{
		done: make(chan struct{}),
	}
}

func (wg *CustomWaitGroup) Add(delta int) {
	newVal := atomic.AddInt32(&wg.counter, int32(delta))
	if newVal < 0 {
		panic("sync: negative CustomWaitGroup counter")
	}
}

func (wg *CustomWaitGroup) Done() {
	newVal := atomic.AddInt32(&wg.counter, -1)
	if newVal < 0 {
		panic("sync: negative CustomWaitGroup counter")
	}

	if newVal == 0 {
		close(wg.done)
	}
}

func (wg *CustomWaitGroup) Wait() {
	if atomic.LoadInt32(&wg.counter) == 0 {
		return
	}
	<-wg.done
}

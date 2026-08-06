package main

import (
	"sync"
)

func fanIn(chans ...chan int) chan int {
	out := make(chan int)

	go func() {
		wg := &sync.WaitGroup{}
		for _, ch := range chans {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for e := range ch {
					out <- e
				}
			}()
		}

		wg.Wait()
		close(out)
	}()

	return out
}

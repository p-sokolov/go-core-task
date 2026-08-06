package main

import (
	"math"
)

func pipeline(in <-chan uint8) <-chan float64 {
	out := make(chan float64)

	go func() {
		defer close(out)
		for e := range in {
			cube := math.Pow(float64(e), 3)
			out <- cube
		}
	}()

	return out
}
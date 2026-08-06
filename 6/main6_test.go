package main

import (
	"context"
	"testing"
	"time"
)

func TestRNGProducesValue(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := rng(ctx)

	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("rng did not produce a value within 1 second")
	}
}

func TestRNGStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	ch := rng(ctx)

	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("rng did not start")
	}

	cancel()

	select {
	case _, ok := <-ch:
		if ok {
			t.Fatal("expected channel to be closed after context cancellation")
		}
	case <-time.After(time.Second):
		t.Fatal("channel was not closed after context cancellation")
	}
}

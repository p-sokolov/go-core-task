package main

import (
	"reflect"
	"sort"
	"testing"
)

func makeChan(values ...int) chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)
		for _, v := range values {
			ch <- v
		}
	}()

	return ch
}

func TestFanIn(t *testing.T) {
	ch1 := makeChan(1, 2)
	ch2 := makeChan(3, 4)
	ch3 := makeChan(5)

	out := fanIn(ch1, ch2, ch3)

	var got []int
	for v := range out {
		got = append(got, v)
	}

	sort.Ints(got)
	expected := []int{1, 2, 3, 4, 5}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("fanIn() = %v, expected %v", got, expected)
	}
}

func TestFanInEmptyChannels(t *testing.T) {
	ch1 := makeChan()
	ch2 := makeChan()
	ch3 := makeChan()

	out := fanIn(ch1, ch2, ch3)

	var got []int
	for v := range out {
		got = append(got, v)
	}

	if len(got) != 0 {
		t.Errorf("expected empty result, got %v", got)
	}
}

func TestFanInSingleChannel(t *testing.T) {
	ch := makeChan(10, 20, 30)

	out := fanIn(ch)

	var got []int
	for v := range out {
		got = append(got, v)
	}

	expected := []int{10, 20, 30}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("fanIn() = %v, expected %v", got, expected)
	}
}

func TestFanInNoChannels(t *testing.T) {
	out := fanIn()

	_, ok := <-out
	if ok {
		t.Fatal("expected closed channel")
	}
}

package main

import (
	"fmt"
	"math/rand"
)

func sliceExample(slice []int) []int {
	res := make([]int, 0)
	for _, e := range slice {
		if e%2 == 0 {
			res = append(res, e)
		}
	}
	return res
}

func addElements(slice []int, n int) []int {
	out := make([]int, 0, len(slice)+1)
	copy(out, slice)
	out = append(slice, n)
	return out
}

func copySlice(slice []int) []int {
	out := make([]int, len(slice))
	copy(out, slice)
	return out
}

func removeElement(slice []int, index int) []int {
	if index < 0 || index >= len(slice) {
		return slice
	}

	result := make([]int, 0, len(slice)-1)
	result = append(result, slice[:index]...)
	result = append(result, slice[index+1:]...)

	return result
}

func main() {
	originalSlice := make([]int, 10)
	for i := 0; i < 10; i++ {
		originalSlice[i] = rand.Intn(100)
	}

	fmt.Println("Original:", originalSlice)

	even := sliceExample(originalSlice)
	fmt.Println("Even:", even)

	added := addElements(originalSlice, 100)
	fmt.Println("Added:", added)

	copied := copySlice(originalSlice)

	originalSlice[0] = -1

	fmt.Println("Original changed:", originalSlice)
	fmt.Println("Copy:", copied)

	removed := removeElement(originalSlice, 3)
	fmt.Println("Removed:", removed)
}

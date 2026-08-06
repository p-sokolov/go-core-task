package main

import (
	"reflect"
	"testing"
)

func TestSliceExample(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "mixed numbers",
			input:    []int{1, 2, 3, 4, 5, 6},
			expected: []int{2, 4, 6},
		},
		{
			name:     "all even",
			input:    []int{2, 4, 6},
			expected: []int{2, 4, 6},
		},
		{
			name:     "all odd",
			input:    []int{1, 3, 5},
			expected: []int{},
		},
		{
			name:     "empty slice",
			input:    []int{},
			expected: []int{},
		},
	}

	for _, tt := range tests {
		got := sliceExample(tt.input)

		if !reflect.DeepEqual(got, tt.expected) {
			t.Errorf("%s: got %v, expected %v", tt.name, got, tt.expected)
		}
	}
}

func TestAddElements(t *testing.T) {
	input := []int{1, 2, 3}

	got := addElements(input, 4)
	expected := []int{1, 2, 3, 4}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("got %v, expected %v", got, expected)
	}

	if !reflect.DeepEqual(input, []int{1, 2, 3}) {
		t.Errorf("original slice was modified")
	}
}

func TestCopySlice(t *testing.T) {
	original := []int{10, 20, 30}

	copied := copySlice(original)

	original[0] = 100
	expected := []int{10, 20, 30}

	if !reflect.DeepEqual(copied, expected) {
		t.Errorf("copy = %v, expected %v", copied, expected)
	}
}

func TestRemoveElement(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		index    int
		expected []int
	}{
		{
			name:     "remove first",
			input:    []int{1, 2, 3},
			index:    0,
			expected: []int{2, 3},
		},
		{
			name:     "remove middle",
			input:    []int{1, 2, 3, 4},
			index:    2,
			expected: []int{1, 2, 4},
		},
		{
			name:     "remove last",
			input:    []int{1, 2, 3},
			index:    2,
			expected: []int{1, 2},
		},
		{
			name:     "invalid index",
			input:    []int{1, 2, 3},
			index:    5,
			expected: []int{1, 2, 3},
		},
		{
			name:     "negative index",
			input:    []int{1, 2, 3},
			index:    -1,
			expected: []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		got := removeElement(tt.input, tt.index)

		if !reflect.DeepEqual(got, tt.expected) {
			t.Errorf("%s: got %v, expected %v", tt.name, got, tt.expected)
		}
	}
}

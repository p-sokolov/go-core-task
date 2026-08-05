package main

import (
	"reflect"
	"testing"
)

func TestDifference(t *testing.T) {
	tests := []struct {
		name     string
		slice1   []string
		slice2   []string
		expected []string
	}{
		{
			name:     "base example",
			slice1:   []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"},
			slice2:   []string{"banana", "date", "fig"},
			expected: []string{"apple", "cherry", "43", "lead", "gno1"},
		},
		{
			name:         "empty second slice",
			slice1:       []string{"a", "b", "c"},
			slice2:       []string{},
			expected: []string{"a", "b", "c"},
		},
		{
			name:     "empty first slice",
			slice1:   []string{},
			slice2:   []string{"a", "b"},
			expected: []string{},
		},
		{
			name:     "all elements removed",
			slice1:   []string{"a", "b"},
			slice2:   []string{"a", "b", "c"},
			expected: []string{},
		},
		{
			name:     "no common elements",
			slice1:   []string{"x", "y"},
			slice2:   []string{"a", "b"},
			expected: []string{"x", "y"},
		},
		{
			name:     "duplicates in first slice",
			slice1:   []string{"a", "b", "a", "c"},
			slice2:   []string{"b"},
			expected: []string{"a", "a", "c"},
		},
		{
			name:     "duplicates in second slice",
			slice1:   []string{"a", "b", "c"},
			slice2:   []string{"b", "b", "b"},
			expected: []string{"a", "c"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := difference(tt.slice1, tt.slice2)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Difference() = %v, expected %v", got, tt.expected)
			}
		})
	}
}

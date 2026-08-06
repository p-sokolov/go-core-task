package main

import (
	"reflect"
	"testing"
)

func TestIntersect(t *testing.T) {
	tests := []struct {
		name         string
		s1           []int
		s2           []int
		expectedBool bool
		expected     []int
	}{
		{
			name:         "base example",
			s1:           []int{65, 3, 58, 678, 64},
			s2:           []int{64, 2, 3, 43},
			expectedBool: true,
			expected:     []int{64, 3},
		},
		{
			name:         "no intersection",
			s1:           []int{1, 2, 3},
			s2:           []int{4, 5, 6},
			expectedBool: false,
			expected:     []int{},
		},
		{
			name:         "empty first slice",
			s1:           []int{},
			s2:           []int{1, 2, 3},
			expectedBool: false,
			expected:     []int{},
		},
		{
			name:         "empty second slice",
			s1:           []int{1, 2, 3},
			s2:           []int{},
			expectedBool: false,
			expected:     []int{},
		},
		{
			name:         "both slices empty",
			s1:           []int{},
			s2:           []int{},
			expectedBool: false,
			expected:     []int{},
		},
		{
			name:         "all elements intersect",
			s1:           []int{1, 2, 3},
			s2:           []int{3, 2, 1},
			expectedBool: true,
			expected:     []int{3, 2, 1},
		},
		{
			name:         "duplicates in second slice",
			s1:           []int{1, 2, 3},
			s2:           []int{2, 2, 2},
			expectedBool: true,
			expected:     []int{2},
		},
		{
			name:         "duplicates in both slices",
			s1:           []int{1, 1, 2},
			s2:           []int{1, 1, 2, 2},
			expectedBool: true,
			expected:     []int{1, 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotBool, got := intersect(tt.s1, tt.s2)

			if gotBool != tt.expectedBool {
				t.Errorf("union() bool = %v, expected %v", gotBool, tt.expectedBool)
			}

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("union() slice = %v, expected %v", got, tt.expected)
			}
		})
	}
}

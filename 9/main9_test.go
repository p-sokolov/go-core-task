package main

import (
	"testing"
)

func TestPipeline(t *testing.T) {
	tests := []struct {
		name     string
		input    []uint8
		expected []float64
	}{
		{
			name:     "base example",
			input:    []uint8{0, 1, 2, 3, 5, 10},
			expected: []float64{0, 1, 8, 27, 125, 1000},
		},
		{
			name:     "empty chan",
			input:    []uint8{},
			expected: []float64{},
		},
		{
			name:     "max value uint8",
			input:    []uint8{255},
			expected: []float64{16581375}, 
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := make(chan uint8)
			out := pipeline(in)

			go func() {
				defer close(in)
				for _, num := range tt.input {
					in <- num
				}
			}()

			var result []float64
			for val := range out {
				result = append(result, val)
			}

			if len(result) != len(tt.expected) {
				t.Fatalf("expected len %d, got %d", len(tt.expected), len(result))
			}

			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("On index %d: expected %f, got %f", i, tt.expected[i], result[i])
				}
			}
		})
	}
}
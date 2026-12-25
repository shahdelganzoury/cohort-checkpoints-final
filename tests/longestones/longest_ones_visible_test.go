package main

import "testing"

func TestLevel5_LongestOnes_Visible(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		k        int
		expected int
	}{
		{"example_1", []int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}, 2, 6},
		{"example_2", []int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1}, 3, 10},
		{"example_3_no_flips_no_ones", []int{0, 0, 0}, 0, 0},
		{"all_ones_no_flips", []int{1, 1, 1}, 0, 3},
		{"more_flips_than_zeros", []int{0, 0, 0}, 5, 3},
		{"empty_slice", nil, 2, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := LongestOnes(tc.nums, tc.k)
			if got != tc.expected {
				t.Fatalf("LongestOnes(%v, %d) = %d; want %d", tc.nums, tc.k, got, tc.expected)
			}
		})
	}
}

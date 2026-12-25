package main

import "testing"

func TestLevel2_CountWindows_Visible(t *testing.T) {
	tests := []struct {
		name      string
		nums      []int
		k         int
		threshold int
		expected  int
	}{
		{"example_1", []int{2, 2, 2, 2, 5, 5, 5, 8}, 3, 4, 3},
		{"example_2", []int{11, 13, 17, 23, 29, 31, 7, 5, 2, 3}, 3, 5, 6},
		{"example_3_k_larger_than_slice", []int{1, 2}, 3, 1, 0},
		{"threshold_zero_counts_every_window", []int{1, 1, 1}, 2, 0, 2},
		{"k_is_one", []int{1, 5, 2}, 1, 2, 2},
		{"average_just_below_threshold", []int{3, 3, 3}, 3, 4, 0},
		{"average_exactly_threshold", []int{3, 5}, 2, 4, 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CountWindows(tc.nums, tc.k, tc.threshold)
			if got != tc.expected {
				t.Fatalf("CountWindows(%v, %d, %d) = %d; want %d", tc.nums, tc.k, tc.threshold, got, tc.expected)
			}
		})
	}
}

package main

import "testing"

func TestLevel3_MinSubArrayLen_Visible(t *testing.T) {
	tests := []struct {
		name     string
		target   int
		nums     []int
		expected int
	}{
		{"example_1", 7, []int{2, 3, 1, 2, 4, 3}, 2},
		{"example_2_single_element", 4, []int{1, 4, 4}, 1},
		{"example_3_not_reachable", 11, []int{1, 1, 1, 1, 1, 1, 1, 1}, 0},
		{"whole_slice_needed", 15, []int{1, 2, 3, 4, 5}, 5},
		{"empty_slice", 3, nil, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MinSubArrayLen(tc.target, tc.nums)
			if got != tc.expected {
				t.Fatalf("MinSubArrayLen(%d, %v) = %d; want %d", tc.target, tc.nums, got, tc.expected)
			}
		})
	}
}

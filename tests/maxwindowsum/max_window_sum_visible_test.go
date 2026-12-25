package main

import "testing"

func TestLevel1_MaxWindowSum_Visible(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		k        int
		expected int
	}{
		{"example_1", []int{2, 1, 5, 1, 3, 2}, 3, 9},
		{"example_2_negative_answer", []int{-3, -1, -2}, 2, -3},
		{"example_3_k_larger_than_slice", []int{4}, 5, 0},
		{"k_equals_length", []int{7, 7, 7}, 3, 21},
		{"k_is_one", []int{1, 2, 3}, 1, 3},
		{"empty_slice", nil, 1, 0},
		{"k_is_zero", []int{1, 2}, 0, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MaxWindowSum(tc.nums, tc.k)
			if got != tc.expected {
				t.Fatalf("MaxWindowSum(%v, %d) = %d; want %d", tc.nums, tc.k, got, tc.expected)
			}
		})
	}
}

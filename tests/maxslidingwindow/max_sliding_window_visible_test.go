package main

import "testing"

func visibleEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestLevel8_MaxSlidingWindow_Visible(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		k        int
		expected []int
	}{
		{"example_1", []int{1, 3, -1, -3, 5, 3, 6, 7}, 3, []int{3, 3, 5, 5, 6, 7}},
		{"example_2_single_element", []int{1}, 1, []int{1}},
		{"example_3_single_window", []int{9, 11}, 2, []int{11}},
		{"decreasing_values", []int{4, 3, 2, 1}, 2, []int{4, 3, 2}},
		{"k_is_one", []int{5, 1, 4}, 1, []int{5, 1, 4}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MaxSlidingWindow(tc.nums, tc.k)
			if !visibleEqual(got, tc.expected) {
				t.Fatalf("MaxSlidingWindow(%v, %d) = %v; want %v", tc.nums, tc.k, got, tc.expected)
			}
		})
	}
}

func TestLevel8_MaxSlidingWindow_NoWindow_Visible(t *testing.T) {
	for _, k := range []int{0, -1, 3} {
		if got := MaxSlidingWindow([]int{1, 2}, k); got != nil {
			t.Fatalf("MaxSlidingWindow([1 2], %d) must return nil; got %v", k, got)
		}
	}
}

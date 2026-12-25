package main

import "testing"

func TestLevel6_LongestKDistinct_Visible(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		k        int
		expected int
	}{
		{"example_1", "eceba", 2, 3},
		{"example_2_single_character", "aa", 1, 2},
		{"example_3_k_zero", "abc", 0, 0},
		{"window_must_shrink", "abaccc", 2, 4},
		{"k_larger_than_alphabet", "abc", 10, 3},
		{"empty_string", "", 3, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := LongestKDistinct(tc.s, tc.k)
			if got != tc.expected {
				t.Fatalf("LongestKDistinct(%q, %d) = %d; want %d", tc.s, tc.k, got, tc.expected)
			}
		})
	}
}

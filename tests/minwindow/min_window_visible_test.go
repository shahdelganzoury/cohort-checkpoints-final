package main

import "testing"

func TestLevel7_MinWindow_Visible(t *testing.T) {
	tests := []struct {
		name     string
		s, t     string
		expected string
	}{
		{"example_1", "ADOBECODEBANC", "ABC", "BANC"},
		{"example_2_whole_string", "a", "a", "a"},
		{"example_3_duplicates_needed", "a", "aa", ""},
		{"leftmost_of_equal_windows", "ayb__bza", "ab", "ayb"},
		{"empty_t", "abc", "", ""},
		{"empty_s", "", "a", ""},
		{"case_sensitive", "Aa", "a", "a"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MinWindow(tc.s, tc.t)
			if got != tc.expected {
				t.Fatalf("MinWindow(%q, %q) = %q; want %q", tc.s, tc.t, got, tc.expected)
			}
		})
	}
}

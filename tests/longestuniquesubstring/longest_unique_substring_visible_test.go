package main

import "testing"

func TestLevel4_LengthOfLongestSubstring_Visible(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		expected int
	}{
		{"example_1", "abcabcbb", 3},
		{"example_2_all_same", "bbbbb", 1},
		{"example_3_pwwkew", "pwwkew", 3},
		{"example_4_empty", "", 0},
		{"repeat_behind_the_window", "abba", 2},
		{"left_edge_jumps", "dvdf", 3},
		{"single_space", " ", 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := LengthOfLongestSubstring(tc.s)
			if got != tc.expected {
				t.Fatalf("LengthOfLongestSubstring(%q) = %d; want %d", tc.s, got, tc.expected)
			}
		})
	}
}

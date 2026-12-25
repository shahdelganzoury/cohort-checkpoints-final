package main

import (
	"fmt"
	"math/rand"
	"testing"
	"time"
)

func hiddenRandomVals(rng *rand.Rand, n, lo, hi int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = lo + rng.Intn(hi-lo+1)
	}
	return out
}

func hiddenRandomString(rng *rand.Rand, n int, alphabet string) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[rng.Intn(len(alphabet))]
	}
	return string(b)
}

func hiddenRepeatByte(c byte, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = c
	}
	return string(b)
}

// maps arbitrary fuzz bytes to ASCII and caps the length
func hiddenASCII(s string, max int) string {
	if len(s) > max {
		s = s[:max]
	}
	b := []byte(s)
	for i := range b {
		b[i] &= 0x7f
	}
	return string(b)
}

func hiddenEqualInts(a, b []int) bool {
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

func hiddenCopy(a []int) []int {
	if a == nil {
		return nil
	}
	return append([]int{}, a...)
}

// hidden reference - do not expose
func hiddenRefLongestUnique(s string) int {
	best := 0
	for i := 0; i < len(s); i++ {
		seen := map[byte]bool{}
		for j := i; j < len(s); j++ {
			if seen[s[j]] {
				break
			}
			seen[s[j]] = true
			if j-i+1 > best {
				best = j - i + 1
			}
		}
	}
	return best
}

func hiddenCallLevel4WithTimeout(s string, timeout time.Duration) (int, error) {
	type result struct {
		value    int
		panicked interface{}
	}
	ch := make(chan result, 1)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				ch <- result{panicked: r}
			}
		}()
		ch <- result{value: LengthOfLongestSubstring(s)}
	}()

	select {
	case res := <-ch:
		if res.panicked != nil {
			return 0, fmt.Errorf("panic: %v", res.panicked)
		}
		return res.value, nil
	case <-time.After(timeout):
		return 0, fmt.Errorf("execution timed out after %v", timeout)
	}
}

// Layer 1: Corner Cases
func TestHiddenLevel4_CornerCases(t *testing.T) {
	tests := []struct {
		name string
		s    string
	}{
		{"example_1", "abcabcbb"},
		{"example_2_all_same", "bbbbb"},
		{"example_3_pwwkew", "pwwkew"},
		{"empty_string", ""},
		{"single_character", "a"},
		{"two_equal_characters", "aa"},
		{"two_different_characters", "au"},
		{"all_unique", "abcdefghij"},
		{"repeat_behind_the_window", "abba"},
		{"left_edge_must_never_move_back", "tmmzuxt"},
		{"left_edge_jumps", "dvdf"},
		{"repeat_at_the_end", "abcb"},
		{"repeat_right_after_start", "aab"},
		{"single_space", " "},
		{"spaces_between_letters", "a b c"},
		{"digits_and_symbols", "1234!@#$1234"},
		{"upper_and_lower_case_differ", "aAaA"},
		{"longest_at_the_start", "abcdeafgh"},
		{"longest_at_the_end", "aabbccdefgh"},
		{"every_printable_ascii_once", hiddenPrintable(95)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			want := hiddenRefLongestUnique(tc.s)
			got, err := hiddenCallLevel4WithTimeout(tc.s, 1*time.Second)
			if err != nil {
				t.Fatalf("Hidden test %q failed: %v", tc.name, err)
			}
			if got != want {
				t.Fatalf("Hidden test %q mismatch: s=%q got=%d want=%d", tc.name, tc.s, got, want)
			}
		})
	}
}

// hiddenPrintable returns n printable ASCII characters in a repeating cycle of 95 distinct ones
func hiddenPrintable(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(32 + i%95)
	}
	return string(b)
}

// Layer 2: Seeded Property Tests (500 trials under plain `go test ./...`)
func TestHiddenLevel4_SeededProperty(t *testing.T) {
	rng := rand.New(rand.NewSource(4004))

	for trial := 0; trial < 500; trial++ {
		alphabet := "abcdefgh"[:2+rng.Intn(7)]
		s := hiddenRandomString(rng, rng.Intn(31), alphabet)

		want := hiddenRefLongestUnique(s)
		got, err := hiddenCallLevel4WithTimeout(s, 500*time.Millisecond)
		if err != nil {
			t.Fatalf("Property trial %d failed: %v", trial, err)
		}
		if got != want {
			t.Fatalf("Property trial %d mismatch! s=%q got=%d want=%d", trial, s, got, want)
		}
	}
}

// Layer 3: Performance Audit
func TestHiddenLevel4_PerformanceAudit(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{"cycle_of_95_distinct_characters", hiddenPrintable(1000000), 95},
		{"one_repeated_character", hiddenRepeatByte('a', 1000000), 1},
		{"two_alternating_characters", hiddenRepeatPair("ab", 500000), 2},
	}

	start := time.Now()
	gots := make([]int, len(tests))
	for idx, tc := range tests {
		var err error
		gots[idx], err = hiddenCallLevel4WithTimeout(tc.s, 1*time.Second)
		if err != nil {
			t.Fatalf("Performance audit failed (%s): %v", tc.name, err)
		}
	}
	elapsed := time.Since(start)

	for idx, tc := range tests {
		if gots[idx] != tc.want {
			t.Fatalf("Performance audit failed (%s): got %d want %d", tc.name, gots[idx], tc.want)
		}
	}
	if elapsed > 1*time.Second {
		t.Fatalf("Performance audit failed: took %v (expected < 1s)", elapsed)
	}
}

func hiddenRepeatPair(pair string, times int) string {
	b := make([]byte, 0, len(pair)*times)
	for i := 0; i < times; i++ {
		b = append(b, pair...)
	}
	return string(b)
}

// Layer 4: Native Go Fuzzing
func FuzzHiddenLengthOfLongestSubstring(f *testing.F) {
	f.Add("abcabcbb")
	f.Add("")
	f.Add("pwwkew")
	f.Add("abba")

	f.Fuzz(func(t *testing.T, raw string) {
		s := hiddenASCII(raw, 60)

		want := hiddenRefLongestUnique(s)
		got := LengthOfLongestSubstring(s)
		if got != want {
			t.Fatalf("Fuzz mismatch! s=%q got=%d want=%d", s, got, want)
		}
	})
}

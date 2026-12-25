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
func hiddenRefKDistinct(s string, k int) int {
	if k <= 0 {
		return 0
	}
	best := 0
	for i := 0; i < len(s); i++ {
		seen := map[byte]bool{}
		for j := i; j < len(s); j++ {
			seen[s[j]] = true
			if len(seen) > k {
				break
			}
			if j-i+1 > best {
				best = j - i + 1
			}
		}
	}
	return best
}

func hiddenRepeatPair(pair string, times int) string {
	b := make([]byte, 0, len(pair)*times)
	for i := 0; i < times; i++ {
		b = append(b, pair...)
	}
	return string(b)
}

func hiddenCallLevel6WithTimeout(s string, k int, timeout time.Duration) (int, error) {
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
		ch <- result{value: LongestKDistinct(s, k)}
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
func TestHiddenLevel6_CornerCases(t *testing.T) {
	tests := []struct {
		name string
		s    string
		k    int
	}{
		{"example_1", "eceba", 2},
		{"example_2_single_character", "aa", 1},
		{"example_3_k_zero", "abc", 0},
		{"k_negative", "abc", -3},
		{"empty_string", "", 2},
		{"empty_string_k_zero", "", 0},
		{"single_character", "a", 1},
		{"k_one_picks_longest_run", "aabbbcc", 1},
		{"k_equals_distinct_count", "abcabc", 3},
		{"k_larger_than_distinct_count", "abcabc", 100},
		{"window_must_shrink", "abaccc", 2},
		{"shrinking_removes_several_characters", "abcaaaa", 2},
		{"longest_at_the_end", "abcbbbb", 2},
		{"longest_at_the_start", "aaaabcd", 2},
		{"all_distinct_characters", "abcdefg", 3},
		{"all_the_same_character", "zzzzzz", 1},
		{"spaces_and_digits", "a 1 a 1 b", 3},
		{"case_sensitive", "aAaAbB", 2},
		{"two_characters_k_two", "ababababab", 2},
		{"two_characters_k_one", "ababababab", 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			want := hiddenRefKDistinct(tc.s, tc.k)
			got, err := hiddenCallLevel6WithTimeout(tc.s, tc.k, 1*time.Second)
			if err != nil {
				t.Fatalf("Hidden test %q failed: %v", tc.name, err)
			}
			if got != want {
				t.Fatalf("Hidden test %q mismatch: s=%q k=%d got=%d want=%d", tc.name, tc.s, tc.k, got, want)
			}
		})
	}
}

// Layer 2: Seeded Property Tests (500 trials under plain `go test ./...`)
func TestHiddenLevel6_SeededProperty(t *testing.T) {
	rng := rand.New(rand.NewSource(6006))

	for trial := 0; trial < 500; trial++ {
		alphabet := "abcdef"[:2+rng.Intn(5)]
		s := hiddenRandomString(rng, rng.Intn(31), alphabet)
		k := rng.Intn(9) - 1

		want := hiddenRefKDistinct(s, k)
		got, err := hiddenCallLevel6WithTimeout(s, k, 500*time.Millisecond)
		if err != nil {
			t.Fatalf("Property trial %d failed: %v", trial, err)
		}
		if got != want {
			t.Fatalf("Property trial %d mismatch! s=%q k=%d got=%d want=%d", trial, s, k, got, want)
		}
	}
}

// Layer 3: Performance Audit (restarting the scan from every index fails here)
func TestHiddenLevel6_PerformanceAudit(t *testing.T) {
	rng := rand.New(rand.NewSource(66))
	letters := hiddenRandomString(rng, 200000, "abcdefghijklmnopqrstuvwxyz")

	tests := []struct {
		name string
		s    string
		k    int
		want int
	}{
		{"every_letter_allowed", letters, 26, 200000},
		{"two_alternating_letters_k_one", hiddenRepeatPair("ab", 100000), 1, 1},
		{"two_alternating_letters_k_two", hiddenRepeatPair("ab", 100000), 2, 200000},
		{"one_repeated_letter", hiddenRepeatByte('a', 200000), 1, 200000},
	}

	start := time.Now()
	gots := make([]int, len(tests))
	for idx, tc := range tests {
		var err error
		gots[idx], err = hiddenCallLevel6WithTimeout(tc.s, tc.k, 1*time.Second)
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

// Layer 4: Native Go Fuzzing
func FuzzHiddenLongestKDistinct(f *testing.F) {
	f.Add("eceba", int8(2))
	f.Add("", int8(0))
	f.Add("abaccc", int8(2))

	f.Fuzz(func(t *testing.T, raw string, k int8) {
		s := hiddenASCII(raw, 60)
		kk := int(k) % 12

		want := hiddenRefKDistinct(s, kk)
		got := LongestKDistinct(s, kk)
		if got != want {
			t.Fatalf("Fuzz mismatch! s=%q k=%d got=%d want=%d", s, kk, got, want)
		}
	})
}

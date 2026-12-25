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

// hidden reference - do not expose (shortest first, leftmost first)
func hiddenRefMinWindow(s, t string) string {
	if len(t) == 0 {
		return ""
	}
	for length := len(t); length <= len(s); length++ {
		for i := 0; i+length <= len(s); i++ {
			if hiddenCovers(s[i:i+length], t) {
				return s[i : i+length]
			}
		}
	}
	return ""
}

func hiddenCovers(sub, t string) bool {
	var have [256]int
	for i := 0; i < len(sub); i++ {
		have[sub[i]]++
	}
	for i := 0; i < len(t); i++ {
		have[t[i]]--
		if have[t[i]] < 0 {
			return false
		}
	}
	return true
}

func hiddenCallLevel7WithTimeout(s, t string, timeout time.Duration) (string, error) {
	type result struct {
		value    string
		panicked interface{}
	}
	ch := make(chan result, 1)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				ch <- result{panicked: r}
			}
		}()
		ch <- result{value: MinWindow(s, t)}
	}()

	select {
	case res := <-ch:
		if res.panicked != nil {
			return "", fmt.Errorf("panic: %v", res.panicked)
		}
		return res.value, nil
	case <-time.After(timeout):
		return "", fmt.Errorf("execution timed out after %v", timeout)
	}
}

// Layer 1: Corner Cases
func TestHiddenLevel7_CornerCases(t *testing.T) {
	tests := []struct {
		name string
		s, t string
	}{
		{"example_1", "ADOBECODEBANC", "ABC"},
		{"example_2_whole_string", "a", "a"},
		{"example_3_duplicates_needed", "a", "aa"},
		{"empty_t", "abc", ""},
		{"empty_s", "", "a"},
		{"both_empty", "", ""},
		{"t_longer_than_s", "ab", "abc"},
		{"t_equals_s", "abc", "abc"},
		{"t_is_a_permutation_of_s", "abc", "cba"},
		{"character_missing_from_s", "abcdef", "abz"},
		{"duplicates_in_t", "aabdecaa", "aab"},
		{"duplicates_must_all_be_present", "aaflslflsldkalskaaa", "aaa"},
		{"leftmost_of_equal_windows", "ayb__bza", "ab"},
		{"leftmost_of_equal_windows_2", "abcab", "ab"},
		{"case_sensitive", "Aa", "a"},
		{"window_at_the_start", "abcxxxxx", "abc"},
		{"window_at_the_end", "xxxxxcba", "abc"},
		{"single_character_window", "xxaxx", "a"},
		{"minimum_is_not_the_first_valid_window", "abcdbbbca", "abc"},
		{"repeated_character_in_t_and_s", "bbaa", "aba"},
		{"spaces_and_symbols", "a b!c  b", "b c"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			want := hiddenRefMinWindow(tc.s, tc.t)
			got, err := hiddenCallLevel7WithTimeout(tc.s, tc.t, 1*time.Second)
			if err != nil {
				t.Fatalf("Hidden test %q failed: %v", tc.name, err)
			}
			if got != want {
				t.Fatalf("Hidden test %q mismatch: s=%q t=%q got=%q want=%q", tc.name, tc.s, tc.t, got, want)
			}
		})
	}
}

// Layer 2: Seeded Property Tests (500 trials under plain `go test ./...`)
func TestHiddenLevel7_SeededProperty(t *testing.T) {
	rng := rand.New(rand.NewSource(7007))

	for trial := 0; trial < 500; trial++ {
		s := hiddenRandomString(rng, rng.Intn(26), "abcd")
		tt := hiddenRandomString(rng, rng.Intn(6), "abcd")

		want := hiddenRefMinWindow(s, tt)
		got, err := hiddenCallLevel7WithTimeout(s, tt, 500*time.Millisecond)
		if err != nil {
			t.Fatalf("Property trial %d failed: %v", trial, err)
		}
		if got != want {
			t.Fatalf("Property trial %d mismatch! s=%q t=%q got=%q want=%q", trial, s, tt, got, want)
		}
	}
}

// Layer 3: Performance Audit (checking every substring fails here)
func TestHiddenLevel7_PerformanceAudit(t *testing.T) {
	rng := rand.New(rand.NewSource(77))
	long := "a" + hiddenRepeatByte('b', 50000) + "c"

	tests := []struct {
		name string
		s, t string
		want string
	}{
		{"one_long_window", hiddenRepeatByte('x', 30000) + long + hiddenRepeatByte('x', 30000), "abc", long},
		{"impossible_character", hiddenRandomString(rng, 100000, "abcdefghijklmnopqrstuvwxy"), "z", ""},
		{"many_duplicates_needed", hiddenRepeatByte('a', 100000), hiddenRepeatByte('a', 50000), hiddenRepeatByte('a', 50000)},
	}

	start := time.Now()
	gots := make([]string, len(tests))
	for idx, tc := range tests {
		var err error
		gots[idx], err = hiddenCallLevel7WithTimeout(tc.s, tc.t, 1*time.Second)
		if err != nil {
			t.Fatalf("Performance audit failed (%s): %v", tc.name, err)
		}
	}
	elapsed := time.Since(start)

	for idx, tc := range tests {
		if gots[idx] != tc.want {
			t.Fatalf("Performance audit failed (%s): got a window of length %d; want length %d", tc.name, len(gots[idx]), len(tc.want))
		}
	}
	if elapsed > 1*time.Second {
		t.Fatalf("Performance audit failed: took %v (expected < 1s)", elapsed)
	}
}

// Layer 4: Native Go Fuzzing
func FuzzHiddenMinWindow(f *testing.F) {
	f.Add("ADOBECODEBANC", "ABC")
	f.Add("a", "aa")
	f.Add("", "")
	f.Add("ayb__bza", "ab")

	f.Fuzz(func(t *testing.T, rawS, rawT string) {
		s, tt := hiddenASCII(rawS, 40), hiddenASCII(rawT, 6)

		want := hiddenRefMinWindow(s, tt)
		got := MinWindow(s, tt)
		if got != want {
			t.Fatalf("Fuzz mismatch! s=%q t=%q got=%q want=%q", s, tt, got, want)
		}
	})
}

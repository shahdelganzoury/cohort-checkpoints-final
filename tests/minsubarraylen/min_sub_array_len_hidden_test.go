package main

import (
	"fmt"
	"math/rand"
	"sort"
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
func hiddenRefMinSubArrayLen(target int, nums []int) int {
	best := 0
	for i := range nums {
		sum := 0
		for j := i; j < len(nums); j++ {
			sum += nums[j]
			if sum >= target {
				if best == 0 || j-i+1 < best {
					best = j - i + 1
				}
				break
			}
		}
	}
	return best
}

func hiddenCallLevel3WithTimeout(target int, nums []int, timeout time.Duration) (int, error) {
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
		ch <- result{value: MinSubArrayLen(target, nums)}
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
func TestHiddenLevel3_CornerCases(t *testing.T) {
	tests := []struct {
		name   string
		target int
		nums   []int
	}{
		{"example_1", 7, []int{2, 3, 1, 2, 4, 3}},
		{"example_2_single_element", 4, []int{1, 4, 4}},
		{"example_3_not_reachable", 11, []int{1, 1, 1, 1, 1, 1, 1, 1}},
		{"empty_slice", 5, []int{}},
		{"nil_slice", 5, nil},
		{"single_element_enough", 3, []int{5}},
		{"single_element_exactly_enough", 5, []int{5}},
		{"single_element_not_enough", 6, []int{5}},
		{"target_one", 1, []int{3, 1, 4}},
		{"target_equals_total_sum", 10, []int{1, 2, 3, 4}},
		{"target_exceeds_total_sum_by_one", 11, []int{1, 2, 3, 4}},
		{"huge_target", 1000000000, []int{10000, 10000, 10000}},
		{"best_window_at_the_start", 9, []int{5, 4, 1, 1, 1, 1}},
		{"best_window_at_the_end", 9, []int{1, 1, 1, 1, 4, 5}},
		{"best_window_in_the_middle", 10, []int{1, 1, 6, 4, 1, 1}},
		{"all_equal_values", 6, []int{2, 2, 2, 2, 2}},
		{"one_big_value_among_small", 8, []int{1, 1, 8, 1, 1}},
		{"ties_between_windows", 6, []int{3, 3, 1, 3, 3}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := hiddenCopy(tc.nums)
			want := hiddenRefMinSubArrayLen(tc.target, tc.nums)
			got, err := hiddenCallLevel3WithTimeout(tc.target, tc.nums, 1*time.Second)
			if err != nil {
				t.Fatalf("Hidden test %q failed: %v", tc.name, err)
			}
			if got != want {
				t.Fatalf("Hidden test %q mismatch: target=%d nums=%v got=%d want=%d", tc.name, tc.target, tc.nums, got, want)
			}
			if !hiddenEqualInts(tc.nums, original) {
				t.Fatalf("Hidden test %q: the input slice must not be modified", tc.name)
			}
		})
	}
}

// Layer 2: Seeded Property Tests (500 trials under plain `go test ./...`)
func TestHiddenLevel3_SeededProperty(t *testing.T) {
	rng := rand.New(rand.NewSource(3003))

	for trial := 0; trial < 500; trial++ {
		nums := hiddenRandomVals(rng, rng.Intn(31), 1, 10)
		target := 1 + rng.Intn(60)

		want := hiddenRefMinSubArrayLen(target, nums)
		got, err := hiddenCallLevel3WithTimeout(target, nums, 500*time.Millisecond)
		if err != nil {
			t.Fatalf("Property trial %d failed: %v", trial, err)
		}
		if got != want {
			t.Fatalf("Property trial %d mismatch! target=%d nums=%v got=%d want=%d", trial, target, nums, got, want)
		}
	}
}

// Layer 3: Performance Audit (trying every start with a fresh inner loop fails here)
func TestHiddenLevel3_PerformanceAudit(t *testing.T) {
	rng := rand.New(rand.NewSource(33))
	n := 100000
	nums := hiddenRandomVals(rng, n, 1, 10)
	prefix := make([]int, n+1)
	for i, v := range nums {
		prefix[i+1] = prefix[i] + v
	}
	total := prefix[n]

	targets := []int{300000, total + 1, 1, total}
	wants := make([]int, len(targets))
	for idx, target := range targets {
		best := 0
		for i := 0; i < n; i++ {
			j := sort.Search(n+1, func(j int) bool { return prefix[j] >= prefix[i]+target })
			if j <= n && (best == 0 || j-i < best) {
				best = j - i
			}
		}
		wants[idx] = best
	}

	start := time.Now()
	gots := make([]int, len(targets))
	for idx, target := range targets {
		var err error
		gots[idx], err = hiddenCallLevel3WithTimeout(target, nums, 1*time.Second)
		if err != nil {
			t.Fatalf("Performance audit failed (target=%d): %v", target, err)
		}
	}
	elapsed := time.Since(start)

	for idx, target := range targets {
		if gots[idx] != wants[idx] {
			t.Fatalf("Performance audit failed (target=%d): got %d want %d", target, gots[idx], wants[idx])
		}
	}
	if elapsed > 1*time.Second {
		t.Fatalf("Performance audit failed: took %v (expected < 1s)", elapsed)
	}
}

// Layer 4: Native Go Fuzzing
func FuzzHiddenMinSubArrayLen(f *testing.F) {
	f.Add(int64(1), uint8(8), uint16(7))
	f.Add(int64(2), uint8(0), uint16(1))
	f.Add(int64(3), uint8(40), uint16(300))

	f.Fuzz(func(t *testing.T, seed int64, n uint8, target uint16) {
		rng := rand.New(rand.NewSource(seed))
		nums := hiddenRandomVals(rng, int(n)%50, 1, 10)
		tg := int(target)%120 + 1

		want := hiddenRefMinSubArrayLen(tg, nums)
		got := MinSubArrayLen(tg, nums)
		if got != want {
			t.Fatalf("Fuzz mismatch! target=%d nums=%v got=%d want=%d", tg, nums, got, want)
		}
	})
}

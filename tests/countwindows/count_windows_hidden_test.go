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
func hiddenRefCountWindows(nums []int, k, threshold int) int {
	if k <= 0 || k > len(nums) {
		return 0
	}
	count := 0
	for i := 0; i+k <= len(nums); i++ {
		sum := 0
		for j := i; j < i+k; j++ {
			sum += nums[j]
		}
		if sum >= k*threshold {
			count++
		}
	}
	return count
}

func hiddenCallLevel2WithTimeout(nums []int, k, threshold int, timeout time.Duration) (int, error) {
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
		ch <- result{value: CountWindows(nums, k, threshold)}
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
func TestHiddenLevel2_CornerCases(t *testing.T) {
	tests := []struct {
		name      string
		nums      []int
		k         int
		threshold int
	}{
		{"example_1", []int{2, 2, 2, 2, 5, 5, 5, 8}, 3, 4},
		{"example_2", []int{11, 13, 17, 23, 29, 31, 7, 5, 2, 3}, 3, 5},
		{"example_3_k_larger_than_slice", []int{1, 2}, 3, 1},
		{"threshold_zero", []int{1, 1, 1, 1}, 2, 0},
		{"threshold_too_high", []int{1, 2, 3}, 2, 10000},
		{"average_exactly_threshold", []int{3, 5, 4, 4}, 2, 4},
		{"average_just_below", []int{3, 4, 4, 4}, 2, 4},
		{"k_is_one", []int{1, 5, 2, 8}, 1, 2},
		{"k_equals_length_pass", []int{4, 4, 4}, 3, 4},
		{"k_equals_length_fail", []int{4, 4, 3}, 3, 4},
		{"k_zero", []int{1, 2, 3}, 0, 1},
		{"k_negative", []int{1, 2, 3}, -1, 1},
		{"empty_slice", []int{}, 2, 1},
		{"nil_slice", nil, 1, 0},
		{"all_windows_pass", []int{9, 9, 9, 9, 9}, 3, 9},
		{"no_window_passes", []int{1, 1, 1, 1, 1}, 3, 2},
		{"alternating_values", []int{1, 9, 1, 9, 1, 9}, 2, 5},
		{"single_element_passes", []int{5}, 1, 5},
		{"single_element_fails", []int{4}, 1, 5},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := hiddenCopy(tc.nums)
			want := hiddenRefCountWindows(tc.nums, tc.k, tc.threshold)
			got, err := hiddenCallLevel2WithTimeout(tc.nums, tc.k, tc.threshold, 1*time.Second)
			if err != nil {
				t.Fatalf("Hidden test %q failed: %v", tc.name, err)
			}
			if got != want {
				t.Fatalf("Hidden test %q mismatch: nums=%v k=%d threshold=%d got=%d want=%d", tc.name, tc.nums, tc.k, tc.threshold, got, want)
			}
			if !hiddenEqualInts(tc.nums, original) {
				t.Fatalf("Hidden test %q: the input slice must not be modified", tc.name)
			}
		})
	}
}

// Layer 2: Seeded Property Tests (500 trials under plain `go test ./...`)
func TestHiddenLevel2_SeededProperty(t *testing.T) {
	rng := rand.New(rand.NewSource(2002))

	for trial := 0; trial < 500; trial++ {
		n := rng.Intn(31)
		nums := hiddenRandomVals(rng, n, 1, 20)
		k := rng.Intn(n+5) - 1
		threshold := rng.Intn(21)

		want := hiddenRefCountWindows(nums, k, threshold)
		got, err := hiddenCallLevel2WithTimeout(nums, k, threshold, 500*time.Millisecond)
		if err != nil {
			t.Fatalf("Property trial %d failed: %v", trial, err)
		}
		if got != want {
			t.Fatalf("Property trial %d mismatch! nums=%v k=%d threshold=%d got=%d want=%d", trial, nums, k, threshold, got, want)
		}
	}
}

// Layer 3: Performance Audit
func TestHiddenLevel2_PerformanceAudit(t *testing.T) {
	rng := rand.New(rand.NewSource(22))
	n := 1000000
	nums := hiddenRandomVals(rng, n, 1, 10000)
	prefix := make([]int, n+1)
	for i, v := range nums {
		prefix[i+1] = prefix[i] + v
	}

	ks := []int{500000, 1000, 1}
	wants := make([]int, len(ks))
	for idx, k := range ks {
		for i := 0; i+k <= n; i++ {
			if prefix[i+k]-prefix[i] >= k*5000 {
				wants[idx]++
			}
		}
	}

	start := time.Now()
	gots := make([]int, len(ks))
	for idx, k := range ks {
		var err error
		gots[idx], err = hiddenCallLevel2WithTimeout(nums, k, 5000, 1*time.Second)
		if err != nil {
			t.Fatalf("Performance audit failed (k=%d): %v", k, err)
		}
	}
	elapsed := time.Since(start)

	for idx, k := range ks {
		if gots[idx] != wants[idx] {
			t.Fatalf("Performance audit failed (k=%d): got %d want %d", k, gots[idx], wants[idx])
		}
	}
	if elapsed > 1*time.Second {
		t.Fatalf("Performance audit failed: took %v (expected < 1s)", elapsed)
	}
}

// Layer 4: Native Go Fuzzing
func FuzzHiddenCountWindows(f *testing.F) {
	f.Add(int64(1), uint8(8), int8(3), uint8(4))
	f.Add(int64(2), uint8(0), int8(0), uint8(0))
	f.Add(int64(3), uint8(40), int8(-2), uint8(9))

	f.Fuzz(func(t *testing.T, seed int64, n uint8, k int8, threshold uint8) {
		rng := rand.New(rand.NewSource(seed))
		nums := hiddenRandomVals(rng, int(n)%50, 1, 30)
		kk, th := int(k)%60, int(threshold)%35

		want := hiddenRefCountWindows(nums, kk, th)
		got := CountWindows(nums, kk, th)
		if got != want {
			t.Fatalf("Fuzz mismatch! nums=%v k=%d threshold=%d got=%d want=%d", nums, kk, th, got, want)
		}
	})
}

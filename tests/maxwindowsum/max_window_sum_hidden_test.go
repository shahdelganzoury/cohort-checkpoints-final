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
func hiddenRefMaxWindowSum(nums []int, k int) int {
	if k <= 0 || k > len(nums) {
		return 0
	}
	best := 0
	for i := 0; i+k <= len(nums); i++ {
		sum := 0
		for j := i; j < i+k; j++ {
			sum += nums[j]
		}
		if i == 0 || sum > best {
			best = sum
		}
	}
	return best
}

func hiddenCallLevel1WithTimeout(nums []int, k int, timeout time.Duration) (int, error) {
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
		ch <- result{value: MaxWindowSum(nums, k)}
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
func TestHiddenLevel1_CornerCases(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
	}{
		{"example_1", []int{2, 1, 5, 1, 3, 2}, 3},
		{"all_negative", []int{-3, -1, -2}, 2},
		{"all_negative_k_one", []int{-5, -9, -2, -7}, 1},
		{"all_zeros", []int{0, 0, 0, 0}, 2},
		{"single_element", []int{9}, 1},
		{"single_negative_element", []int{-9}, 1},
		{"k_equals_length", []int{1, -2, 3, -4}, 4},
		{"k_larger_than_length", []int{1, 2, 3}, 4},
		{"k_zero", []int{1, 2, 3}, 0},
		{"k_negative", []int{1, 2, 3}, -2},
		{"empty_slice", []int{}, 2},
		{"nil_slice", nil, 0},
		{"best_window_first", []int{9, 9, 1, 1, 1}, 2},
		{"best_window_last", []int{1, 1, 1, 9, 9}, 2},
		{"best_window_in_the_middle", []int{1, 8, 9, 8, 1}, 3},
		{"mixed_signs", []int{5, -10, 6, 7, -1, 2}, 2},
		{"extreme_values", []int{10000, 10000, -10000, 10000}, 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := hiddenCopy(tc.nums)
			want := hiddenRefMaxWindowSum(tc.nums, tc.k)
			got, err := hiddenCallLevel1WithTimeout(tc.nums, tc.k, 1*time.Second)
			if err != nil {
				t.Fatalf("Hidden test %q failed: %v", tc.name, err)
			}
			if got != want {
				t.Fatalf("Hidden test %q mismatch: nums=%v k=%d got=%d want=%d", tc.name, tc.nums, tc.k, got, want)
			}
			if !hiddenEqualInts(tc.nums, original) {
				t.Fatalf("Hidden test %q: the input slice must not be modified", tc.name)
			}
		})
	}
}

// Layer 2: Seeded Property Tests (500 trials under plain `go test ./...`)
func TestHiddenLevel1_SeededProperty(t *testing.T) {
	rng := rand.New(rand.NewSource(1001))

	for trial := 0; trial < 500; trial++ {
		n := rng.Intn(31)
		nums := hiddenRandomVals(rng, n, -20, 20)
		k := rng.Intn(n+5) - 1

		want := hiddenRefMaxWindowSum(nums, k)
		got, err := hiddenCallLevel1WithTimeout(nums, k, 500*time.Millisecond)
		if err != nil {
			t.Fatalf("Property trial %d failed: %v", trial, err)
		}
		if got != want {
			t.Fatalf("Property trial %d mismatch! nums=%v k=%d got=%d want=%d", trial, nums, k, got, want)
		}
	}
}

// Layer 3: Performance Audit (re-adding k elements for every window fails here)
func TestHiddenLevel1_PerformanceAudit(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	n := 1000000
	nums := hiddenRandomVals(rng, n, -10000, 10000)
	prefix := make([]int, n+1)
	for i, v := range nums {
		prefix[i+1] = prefix[i] + v
	}

	ks := []int{500000, 1000, 999999}
	wants := make([]int, len(ks))
	for idx, k := range ks {
		best := prefix[k]
		for i := 1; i+k <= n; i++ {
			if s := prefix[i+k] - prefix[i]; s > best {
				best = s
			}
		}
		wants[idx] = best
	}

	start := time.Now()
	gots := make([]int, len(ks))
	for idx, k := range ks {
		var err error
		gots[idx], err = hiddenCallLevel1WithTimeout(nums, k, 1*time.Second)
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
func FuzzHiddenMaxWindowSum(f *testing.F) {
	f.Add(int64(1), uint8(6), int8(3))
	f.Add(int64(2), uint8(0), int8(0))
	f.Add(int64(3), uint8(40), int8(-4))

	f.Fuzz(func(t *testing.T, seed int64, n uint8, k int8) {
		rng := rand.New(rand.NewSource(seed))
		nums := hiddenRandomVals(rng, int(n)%50, -100, 100)
		kk := int(k) % 60

		want := hiddenRefMaxWindowSum(nums, kk)
		got := MaxWindowSum(nums, kk)
		if got != want {
			t.Fatalf("Fuzz mismatch! nums=%v k=%d got=%d want=%d", nums, kk, got, want)
		}
	})
}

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
func hiddenRefSlidingMax(nums []int, k int) []int {
	if k <= 0 || k > len(nums) {
		return nil
	}
	out := []int{}
	for i := 0; i+k <= len(nums); i++ {
		best := nums[i]
		for j := i + 1; j < i+k; j++ {
			if nums[j] > best {
				best = nums[j]
			}
		}
		out = append(out, best)
	}
	return out
}

func hiddenCheckSliding(nums []int, k int, got []int) string {
	want := hiddenRefSlidingMax(nums, k)
	if want == nil {
		if got != nil {
			return fmt.Sprintf("no window exists: must return nil; got %v", got)
		}
		return ""
	}
	if got == nil || !hiddenEqualInts(got, want) {
		return fmt.Sprintf("got %v want %v", got, want)
	}
	return ""
}

func hiddenCallLevel8WithTimeout(nums []int, k int, timeout time.Duration) ([]int, error) {
	type result struct {
		value    []int
		panicked interface{}
	}
	ch := make(chan result, 1)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				ch <- result{panicked: r}
			}
		}()
		ch <- result{value: MaxSlidingWindow(nums, k)}
	}()

	select {
	case res := <-ch:
		if res.panicked != nil {
			return nil, fmt.Errorf("panic: %v", res.panicked)
		}
		return res.value, nil
	case <-time.After(timeout):
		return nil, fmt.Errorf("execution timed out after %v", timeout)
	}
}

// Layer 1: Corner Cases
func TestHiddenLevel8_CornerCases(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
	}{
		{"example_1", []int{1, 3, -1, -3, 5, 3, 6, 7}, 3},
		{"example_2_single_element", []int{1}, 1},
		{"example_3_single_window", []int{9, 11}, 2},
		{"k_is_one", []int{5, 1, 4, 2}, 1},
		{"k_equals_length", []int{3, 9, 2, 4}, 4},
		{"k_larger_than_length", []int{1, 2}, 3},
		{"k_zero", []int{1, 2, 3}, 0},
		{"k_negative", []int{1, 2, 3}, -2},
		{"empty_slice", []int{}, 1},
		{"empty_slice_k_zero", []int{}, 0},
		{"nil_slice", nil, 2},
		{"all_equal_values", []int{7, 7, 7, 7, 7}, 3},
		{"strictly_increasing", []int{1, 2, 3, 4, 5, 6}, 3},
		{"strictly_decreasing", []int{6, 5, 4, 3, 2, 1}, 3},
		{"all_negative", []int{-5, -2, -8, -1, -9}, 2},
		{"maximum_leaves_the_window", []int{9, 1, 2, 3, 4}, 3},
		{"maximum_is_the_last_element", []int{1, 2, 3, 10}, 2},
		{"equal_maximums_at_the_edges", []int{4, 1, 1, 4, 1, 1, 4}, 4},
		{"zigzag", []int{1, 9, 1, 9, 1, 9}, 2},
		{"large_window_in_the_middle", []int{2, 1, 5, 3, 4, 1, 2}, 5},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := hiddenCopy(tc.nums)
			got, err := hiddenCallLevel8WithTimeout(tc.nums, tc.k, 1*time.Second)
			if err != nil {
				t.Fatalf("Hidden test %q failed: %v", tc.name, err)
			}
			if msg := hiddenCheckSliding(tc.nums, tc.k, got); msg != "" {
				t.Fatalf("Hidden test %q mismatch: nums=%v k=%d: %s", tc.name, tc.nums, tc.k, msg)
			}
			if !hiddenEqualInts(tc.nums, original) {
				t.Fatalf("Hidden test %q: the input slice must not be modified", tc.name)
			}
		})
	}
}

// Layer 2: Seeded Property Tests (500 trials under plain `go test ./...`)
func TestHiddenLevel8_SeededProperty(t *testing.T) {
	rng := rand.New(rand.NewSource(8008))

	for trial := 0; trial < 500; trial++ {
		n := rng.Intn(26)
		nums := hiddenRandomVals(rng, n, -10, 10)
		k := rng.Intn(n+5) - 1

		got, err := hiddenCallLevel8WithTimeout(nums, k, 500*time.Millisecond)
		if err != nil {
			t.Fatalf("Property trial %d failed: %v", trial, err)
		}
		if msg := hiddenCheckSliding(nums, k, got); msg != "" {
			t.Fatalf("Property trial %d mismatch! nums=%v k=%d: %s", trial, nums, k, msg)
		}
	}
}

// Layer 3: Performance Audit (scanning all k elements for every window fails here)
func TestHiddenLevel8_PerformanceAudit(t *testing.T) {
	n, k := 100000, 50000
	decreasing := make([]int, n)
	increasing := make([]int, n)
	for i := range decreasing {
		decreasing[i] = n - i
		increasing[i] = i
	}

	start := time.Now()
	gotDec, err := hiddenCallLevel8WithTimeout(decreasing, k, 1*time.Second)
	if err != nil {
		t.Fatalf("Performance audit failed (decreasing): %v", err)
	}
	gotInc, err := hiddenCallLevel8WithTimeout(increasing, k, 1*time.Second)
	if err != nil {
		t.Fatalf("Performance audit failed (increasing): %v", err)
	}
	gotSame, err := hiddenCallLevel8WithTimeout(hiddenRepeatInts(7, n), k, 1*time.Second)
	if err != nil {
		t.Fatalf("Performance audit failed (equal values): %v", err)
	}
	elapsed := time.Since(start)

	windows := n - k + 1
	if len(gotDec) != windows || len(gotInc) != windows || len(gotSame) != windows {
		t.Fatalf("Performance audit failed: want %d windows; got %d, %d and %d", windows, len(gotDec), len(gotInc), len(gotSame))
	}
	for i := 0; i < windows; i++ {
		if gotDec[i] != decreasing[i] {
			t.Fatalf("Performance audit failed (decreasing): window %d is %d; want %d", i, gotDec[i], decreasing[i])
		}
		if gotInc[i] != increasing[i+k-1] {
			t.Fatalf("Performance audit failed (increasing): window %d is %d; want %d", i, gotInc[i], increasing[i+k-1])
		}
		if gotSame[i] != 7 {
			t.Fatalf("Performance audit failed (equal values): window %d is %d; want 7", i, gotSame[i])
		}
	}
	if elapsed > 1*time.Second {
		t.Fatalf("Performance audit failed: took %v (expected < 1s)", elapsed)
	}
}

func hiddenRepeatInts(v, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = v
	}
	return out
}

// Layer 4: Native Go Fuzzing
func FuzzHiddenMaxSlidingWindow(f *testing.F) {
	f.Add(int64(1), uint8(8), int8(3))
	f.Add(int64(2), uint8(0), int8(0))
	f.Add(int64(3), uint8(40), int8(-3))

	f.Fuzz(func(t *testing.T, seed int64, n uint8, k int8) {
		rng := rand.New(rand.NewSource(seed))
		nums := hiddenRandomVals(rng, int(n)%50, -20, 20)
		kk := int(k) % 55

		got := MaxSlidingWindow(nums, kk)
		if msg := hiddenCheckSliding(nums, kk, got); msg != "" {
			t.Fatalf("Fuzz mismatch! nums=%v k=%d: %s", nums, kk, msg)
		}
	})
}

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
func hiddenRefLongestOnes(nums []int, k int) int {
	best := 0
	for i := range nums {
		zeros := 0
		for j := i; j < len(nums); j++ {
			if nums[j] == 0 {
				zeros++
			}
			if zeros > k {
				break
			}
			if j-i+1 > best {
				best = j - i + 1
			}
		}
	}
	return best
}

func hiddenRepeatInt(v, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func hiddenCallLevel5WithTimeout(nums []int, k int, timeout time.Duration) (int, error) {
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
		ch <- result{value: LongestOnes(nums, k)}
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
func TestHiddenLevel5_CornerCases(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
	}{
		{"example_1", []int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}, 2},
		{"example_2", []int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1}, 3},
		{"example_3_no_flips_no_ones", []int{0, 0, 0}, 0},
		{"empty_slice", []int{}, 3},
		{"nil_slice", nil, 0},
		{"single_one_no_flips", []int{1}, 0},
		{"single_zero_no_flips", []int{0}, 0},
		{"single_zero_one_flip", []int{0}, 1},
		{"all_ones_no_flips", []int{1, 1, 1, 1}, 0},
		{"all_ones_with_flips", []int{1, 1, 1, 1}, 3},
		{"all_zeros_fewer_flips_than_length", []int{0, 0, 0, 0, 0}, 2},
		{"all_zeros_flips_equal_length", []int{0, 0, 0}, 3},
		{"all_zeros_more_flips_than_length", []int{0, 0, 0}, 10},
		{"k_zero_picks_longest_run", []int{1, 1, 0, 1, 1, 1, 0, 1}, 0},
		{"alternating", []int{1, 0, 1, 0, 1, 0, 1}, 2},
		{"zeros_at_both_ends", []int{0, 1, 1, 1, 0}, 1},
		{"best_window_at_the_start", []int{1, 1, 1, 0, 0, 0, 0, 1}, 1},
		{"best_window_at_the_end", []int{1, 0, 0, 0, 0, 1, 1, 1}, 1},
		{"k_equals_total_zeros", []int{1, 0, 1, 0, 1}, 2},
		{"long_gap_of_zeros", []int{1, 1, 0, 0, 0, 0, 0, 1, 1}, 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := hiddenCopy(tc.nums)
			want := hiddenRefLongestOnes(tc.nums, tc.k)
			got, err := hiddenCallLevel5WithTimeout(tc.nums, tc.k, 1*time.Second)
			if err != nil {
				t.Fatalf("Hidden test %q failed: %v", tc.name, err)
			}
			if got != want {
				t.Fatalf("Hidden test %q mismatch: nums=%v k=%d got=%d want=%d", tc.name, tc.nums, tc.k, got, want)
			}
			if !hiddenEqualInts(tc.nums, original) {
				t.Fatalf("Hidden test %q: the input slice must not be modified (the flips are imaginary)", tc.name)
			}
		})
	}
}

// Layer 2: Seeded Property Tests (500 trials under plain `go test ./...`)
func TestHiddenLevel5_SeededProperty(t *testing.T) {
	rng := rand.New(rand.NewSource(5005))

	for trial := 0; trial < 500; trial++ {
		nums := hiddenRandomVals(rng, rng.Intn(31), 0, 1)
		k := rng.Intn(7)

		want := hiddenRefLongestOnes(nums, k)
		got, err := hiddenCallLevel5WithTimeout(nums, k, 500*time.Millisecond)
		if err != nil {
			t.Fatalf("Property trial %d failed: %v", trial, err)
		}
		if got != want {
			t.Fatalf("Property trial %d mismatch! nums=%v k=%d got=%d want=%d", trial, nums, k, got, want)
		}
	}
}

// Layer 3: Performance Audit (restarting the scan from every index fails here)
func TestHiddenLevel5_PerformanceAudit(t *testing.T) {
	alternating := make([]int, 200000)
	for i := range alternating {
		alternating[i] = 1 - i%2 // 1,0,1,0,...
	}

	tests := []struct {
		name string
		nums []int
		k    int
		want int
	}{
		{"all_ones_with_a_few_flips", hiddenRepeatInt(1, 200000), 5, 200000},
		{"all_ones_no_flips", hiddenRepeatInt(1, 200000), 0, 200000},
		{"all_zeros", hiddenRepeatInt(0, 200000), 3, 3},
		{"alternating_with_ten_flips", alternating, 10, 21},
	}

	start := time.Now()
	gots := make([]int, len(tests))
	for idx, tc := range tests {
		var err error
		gots[idx], err = hiddenCallLevel5WithTimeout(tc.nums, tc.k, 1*time.Second)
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
func FuzzHiddenLongestOnes(f *testing.F) {
	f.Add(int64(1), uint8(12), uint8(2))
	f.Add(int64(2), uint8(0), uint8(0))
	f.Add(int64(3), uint8(45), uint8(9))

	f.Fuzz(func(t *testing.T, seed int64, n uint8, k uint8) {
		rng := rand.New(rand.NewSource(seed))
		nums := hiddenRandomVals(rng, int(n)%60, 0, 1)
		kk := int(k) % 10

		want := hiddenRefLongestOnes(nums, kk)
		got := LongestOnes(nums, kk)
		if got != want {
			t.Fatalf("Fuzz mismatch! nums=%v k=%d got=%d want=%d", nums, kk, got, want)
		}
	})
}

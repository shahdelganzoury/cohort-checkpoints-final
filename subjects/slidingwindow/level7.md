# Level 7: Longest Substring With K Distinct

**Difficulty:** Medium  
**Focus:** Track how many distinct characters are inside the window

## Problem

Given a string `s` and an integer `k`, return the length of the longest substring that contains at most `k` distinct characters.

`s` only contains ASCII characters and every byte counts as one character. If `k <= 0`, return `0`.

## Function

```go
func LongestKDistinct(s string, k int) int
```

## Examples

- `s = "eceba"`, `k = 2` returns `3` (substring `"ece"`)
- `s = "aa"`, `k = 1` returns `2` (whole string)
- `s = "abc"`, `k = 0` returns `0` (no distinct characters allowed)
- `s = "abaccc"`, `k = 2` returns `4` (substring `"accc"`)

## Constraints

- `0 <= len(s) <= 1000000`
- `s` consists of ASCII characters.
- `-1000 <= k <= 1000`

## Solution

```go
func LongestKDistinct(s string, k int) int {
	if k <= 0 {
		return 0
	}
	freq := make([]int, 128)
	left, distinct, best := 0, 0, 0
	for right := 0; right < len(s); right++ {
		c := s[right]
		if freq[c] == 0 {
			distinct++
		}
		freq[c]++
		for distinct > k {
			freq[s[left]]--
			if freq[s[left]] == 0 {
				distinct--
			}
			left++
		}
		if right-left+1 > best {
			best = right - left + 1
		}
	}
	return best
}
```

**Key idea:** Track character frequencies and count distinct characters. When distinct exceeds k, shrink from the left. O(n) time, O(1) space (fixed 128-character alphabet).

# Level 8: Minimum Window Substring

**Difficulty:** Hard  
**Focus:** Expand until valid, then shrink as far as possible

## Problem

Given two strings `s` and `t`, return the smallest substring of `s` that contains every character of `t`, counting duplicates: if `t` has two `'a'`, the substring needs at least two `'a'`.

- If no such substring exists, return the empty string `""`.
- If several substrings share the smallest length, return the leftmost one.
- If `t` is empty, return `""`.
- Matching is case-sensitive. Both strings only contain ASCII characters.

## Function

```go
func MinWindow(s, t string) string
```

## Examples

- `s = "ADOBECODEBANC"`, `t = "ABC"` returns `"BANC"`
- `s = "a"`, `t = "a"` returns `"a"`
- `s = "a"`, `t = "aa"` returns `""` (needs two 'a' but s only has one)
- `s = "ayb__bza"`, `t = "ab"` returns `"ayb"`

## Constraints

- `0 <= len(s) <= 1000000`
- `0 <= len(t) <= 1000`
- `s` and `t` consist of ASCII characters.

## Solution

```go
func MinWindow(s, t string) string {
	if len(t) == 0 || len(s) < len(t) {
		return ""
	}
	need := make([]int, 128)
	for i := 0; i < len(t); i++ {
		need[t[i]]++
	}
	missing := len(t)
	left, bestL, bestR := 0, 0, 0
	for right := 0; right < len(s); right++ {
		c := s[right]
		if need[c] > 0 {
			missing--
		}
		need[c]--
		for missing == 0 {
			if bestR == 0 || right-left+1 < bestR-bestL {
				bestL, bestR = left, right+1
			}
			lc := s[left]
			need[lc]++
			if need[lc] > 0 {
				missing++
			}
			left++
		}
	}
	return s[bestL:bestR]
}
```

**Key idea:** Track how many characters from t are still missing. Expand right until all are found, then shrink left as far as possible while still valid. O(n) time, O(1) space.

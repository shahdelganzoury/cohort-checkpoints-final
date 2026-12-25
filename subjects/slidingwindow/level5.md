# Level 5: Longest Unique Substring

**Difficulty:** Medium  
**Focus:** Jump the left edge past the repeated character; never move it back

## Problem

Given a string `s`, return the length of the longest substring that contains no repeating character.

A substring is contiguous. `s` only contains ASCII characters (letters, digits, symbols and spaces), and every byte counts as one character.

## Function

```go
func LengthOfLongestSubstring(s string) int
```

## Examples

- `s = "abcabcbb"` returns `3` (substring `"abc"`)
- `s = "bbbbb"` returns `1` (every substring longer than 1 repeats `"b"`)
- `s = "pwwkew"` returns `3` (substring `"wke"`)
- `s = ""` returns `0`
- `s = "abba"` returns `2` (substring `"ab"` or `"ba"`)

## Constraints

- `0 <= len(s) <= 1000000`
- `s` consists of ASCII characters.

## Solution

```go
func LengthOfLongestSubstring(s string) int {
	lastSeen := make([]int, 128)
	for i := range lastSeen {
		lastSeen[i] = -1
	}
	left, best := 0, 0
	for right := 0; right < len(s); right++ {
		c := s[right]
		if lastSeen[c] >= left {
			left = lastSeen[c] + 1
		}
		lastSeen[c] = right
		if right-left+1 > best {
			best = right - left + 1
		}
	}
	return best
}
```

**Key idea:** Track the last-seen index of each character. When a repeat is found, jump the left edge past the previous occurrence. The left edge only moves forward. O(n) time, O(1) space (fixed 128-character alphabet).

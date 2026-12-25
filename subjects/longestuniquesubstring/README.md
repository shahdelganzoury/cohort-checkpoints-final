## longestuniquesubstring

### Instructions

Given a string `s`, return the length of the longest **substring** that contains no repeating character.

A substring is contiguous. `s` only contains ASCII characters (letters, digits, symbols and spaces), and every byte counts as one character.

Example 1:

```
Input: s = "abcabcbb"
Output: 3
Explanation: The longest substring without repeats is "abc".
```

Example 2:

```
Input: s = "bbbbb"
Output: 1
Explanation: Every substring longer than 1 repeats "b".
```

Example 3:

```
Input: s = "pwwkew"
Output: 3
Explanation: The answer is "wke". Note that "pwke" is a subsequence, not a substring.
```

Example 4:

```
Input: s = ""
Output: 0
Explanation: An empty string has no characters.
```

Constraints:

* `0 <= len(s) <= 1000000`
* `s` consists of ASCII characters.
* Follow up: `O(n)` time and `O(1)` extra memory (the alphabet is fixed).

### Expected function

```go
func LengthOfLongestSubstring(s string) int {

}
```

### Usage

Here is a possible program to test your function:

```go
package main

import (
	"fmt"
)

func main() {
	fmt.Println(LengthOfLongestSubstring("abcabcbb"))
	fmt.Println(LengthOfLongestSubstring("bbbbb"))
	fmt.Println(LengthOfLongestSubstring("pwwkew"))
	fmt.Println(LengthOfLongestSubstring(""))
	fmt.Println(LengthOfLongestSubstring("abba"))
	fmt.Println(LengthOfLongestSubstring("dvdf"))
	fmt.Println(LengthOfLongestSubstring(" "))
}
```

And its output:

```console
$ go run . | cat -e
3$
1$
3$
0$
2$
3$
1$
```

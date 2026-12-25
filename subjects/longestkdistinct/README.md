## longestkdistinct

### Instructions

Given a string `s` and an integer `k`, return the length of the longest substring that contains **at most `k` distinct characters**.

`s` only contains ASCII characters and every byte counts as one character. If `k <= 0`, return `0`.

Example 1:

```
Input: s = "eceba", k = 2
Output: 3
Explanation: The substring "ece" has 2 distinct characters.
```

Example 2:

```
Input: s = "aa", k = 1
Output: 2
Explanation: The whole string has a single distinct character.
```

Example 3:

```
Input: s = "abc", k = 0
Output: 0
Explanation: No distinct characters are allowed, so no non-empty substring fits.
```

Constraints:

* `0 <= len(s) <= 1000000`
* `s` consists of ASCII characters.
* `-1000 <= k <= 1000`
* Follow up: `O(n)` time and `O(1)` extra memory.

### Expected function

```go
func LongestKDistinct(s string, k int) int {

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
	fmt.Println(LongestKDistinct("eceba", 2))
	fmt.Println(LongestKDistinct("aa", 1))
	fmt.Println(LongestKDistinct("abc", 0))
	fmt.Println(LongestKDistinct("abaccc", 2))
	fmt.Println(LongestKDistinct("abc", 10))
	fmt.Println(LongestKDistinct("", 3))
}
```

And its output:

```console
$ go run . | cat -e
3$
2$
0$
4$
3$
0$
```

## minwindow

### Instructions

Given two strings `s` and `t`, return the **smallest substring of `s`** that contains every character of `t`, **counting duplicates**: if `t` has two `'a'`, the substring needs at least two `'a'`.

* If no such substring exists, return the empty string `""`.
* If several substrings share the smallest length, return the **leftmost** one.
* If `t` is empty, return `""`.
* Matching is case-sensitive. Both strings only contain ASCII characters.

Example 1:

```
Input: s = "ADOBECODEBANC", t = "ABC"
Output: "BANC"
Explanation: "BANC" is the shortest substring that contains A, B and C.
```

Example 2:

```
Input: s = "a", t = "a"
Output: "a"
Explanation: The whole string is the window.
```

Example 3:

```
Input: s = "a", t = "aa"
Output: ""
Explanation: t needs two 'a' but s only has one.
```

Constraints:

* `0 <= len(s) <= 1000000`
* `0 <= len(t) <= 1000`
* `s` and `t` consist of ASCII characters.
* Follow up: `O(len(s) + len(t))` time. Count how many characters are still missing instead of comparing two count tables for every position.

### Expected function

```go
func MinWindow(s, t string) string {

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
	fmt.Printf("%q\n", MinWindow("ADOBECODEBANC", "ABC"))
	fmt.Printf("%q\n", MinWindow("a", "a"))
	fmt.Printf("%q\n", MinWindow("a", "aa"))
	fmt.Printf("%q\n", MinWindow("ayb__bza", "ab"))
	fmt.Printf("%q\n", MinWindow("abc", ""))
	fmt.Printf("%q\n", MinWindow("", "a"))
}
```

And its output:

```console
$ go run . | cat -e
"BANC"$
"a"$
""$
"ayb"$
""$
""$
```

## equalcounts

### Instructions

Write a function that takes two `map[string]int` values and returns `true` when they contain the same keys and the same counts.

- A missing key is different from a key whose count is `0`.
- A `nil` map and an empty map are equal.
- Do not change either input.
- Use expected `O(n)` time and `O(1)` extra space, where `n` is the size of the larger map.

### Expected function

```go
func EqualCounts(a, b map[string]int) bool {

}
```

### Usage

Here is a possible program to test your function:

```go
package main

import (
	"fmt"
	"piscine"
)

func main() {
	fmt.Println(piscine.EqualCounts(map[string]int{"x": 0}, map[string]int{"y": 0}))
	fmt.Println(piscine.EqualCounts(nil, map[string]int{}))
	fmt.Println(piscine.EqualCounts(map[string]int{"a": 1}, map[string]int{"a": 2}))
}
```

And its output:

```console
$ go run . | cat -e
false$
true$
false$
$
```

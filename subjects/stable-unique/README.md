## stableunique

### Instructions

Write a function that takes a slice of `string` and returns each distinct string once, in the order of its first appearance.

- Matching is case-sensitive: `go` and `Go` are different strings.
- The empty string is a valid value.
- Do not change the input slice.
- The result must use its own storage.
- A `nil` or empty input may return `nil` or an empty slice.
- Use expected `O(n)` time in the number of strings, apart from the cost of hashing them.

### Expected function

```go
func StableUnique(values []string) []string {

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
	fmt.Println(piscine.StableUnique([]string{"go", "", "go", "Go"}))
	fmt.Println(piscine.StableUnique([]string{"b", "aa", "b", "a", "aa"}))
	fmt.Println(piscine.StableUnique(nil))
}
```

And its output:

```console
$ go run . | cat -e
[go  Go]$
[b aa a]$
[]$
$
```

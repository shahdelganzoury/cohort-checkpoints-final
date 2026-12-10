## reverseinplace

### Instructions

Write a function that reverses the elements of a slice of `int` in place.

- Use `O(n)` time and `O(1)` auxiliary space.
- A `nil` slice and an empty slice are valid.
- Do not change elements outside the supplied slice.

### Expected function

```go
func ReverseInPlace(values []int) {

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
	values := []int{1, 2, 3}
	piscine.ReverseInPlace(values)
	fmt.Println(values)

	one := []int{5}
	piscine.ReverseInPlace(one)
	fmt.Println(one)

	pair := []int{-1, 0, 3, 3}
	piscine.ReverseInPlace(pair)
	fmt.Println(pair)
}
```

And its output:

```console
$ go run . | cat -e
[3 2 1]$
[5]$
[3 3 0 -1]$
$
```

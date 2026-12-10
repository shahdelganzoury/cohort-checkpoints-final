## hopelimination

### Instructions

Write a function that takes `start`, one node of a circular singly linked list, and returns the removed values, in order, as a slice of `int`.

- Repeat until the circle is empty: remove the current node and record its `Val`, then move that many steps forward around the remaining circle.
- Step `1` is the node right after the removed one. The node you land on becomes the current node.
- Take the hop modulo the current circle size. Do not walk more than `size - 1` steps.
- An empty circle (`nil`) returns an empty slice.
- A single node is removed, and the circle is then empty.
- The number of nodes is from `0` to `5000`, and each `Val` is from `1` to `1000000000`.

### Allowed structure

You are allowed to use the following structure. Declare it in your solution file and use it as is:

```go
type ListNode struct {
	Val  int
	Next *ListNode
}
```

### Expected function

```go
func HopEliminate(start *ListNode) []int {

}
```

### Usage

Here is a possible program to test your function (it assumes the structure above is declared in your solution file):

```go
package main

import (
	"fmt"
)

func main() {
	fmt.Println(HopEliminate(ring(3, 1, 4, 1, 5)))
	fmt.Println(HopEliminate(ring(2, 2, 2, 2)))
	fmt.Println(HopEliminate(ring(1000000000, 7, 8)))
	fmt.Println(HopEliminate(ring(9)))
	fmt.Println(HopEliminate(nil))
}

func ring(vals ...int) *ListNode {
	if len(vals) == 0 {
		return nil
	}
	head := &ListNode{Val: vals[0]}
	tail := head
	for _, v := range vals[1:] {
		tail.Next = &ListNode{Val: v}
		tail = tail.Next
	}
	tail.Next = head
	return head
}
```

And its output:

```console
$ go run . | cat -e
[3 1 5 1 4]$
[2 2 2 2]$
[1000000000 8 7]$
[9]$
[]$
```

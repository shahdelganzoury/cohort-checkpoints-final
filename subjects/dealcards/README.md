## dealcards

### Instructions

Write a function that takes the `head` of a singly linked list and an `int` `k`, and returns the heads of `k` hands as a slice of `*ListNode`.

- Deal the nodes the way you deal cards: the 1st node goes to hand `0`, the 2nd to hand `1`, and so on, wrapping back to hand `0` after hand `k-1`.
- Each hand keeps its nodes in their original relative order.
- Reuse the existing nodes. Do not create new ones.
- A hand that receives no node is `nil`.
- If `k` is less than or equal to `0`, the function returns `nil`.
- An empty list returns `k` empty hands.
- The number of nodes is from `0` to `10000`, and `k` is from `-1000` to `10000`.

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
func DealCards(head *ListNode, k int) []*ListNode {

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
	show(DealCards(buildList(1, 2, 3, 4, 5, 6, 7), 3))
	show(DealCards(buildList(10, 20), 4))
	show(DealCards(buildList(5, 6, 7), 1))
	show(DealCards(nil, 2))
	show(DealCards(buildList(1, 2), 0))
}

func buildList(vals ...int) *ListNode {
	var head *ListNode
	for i := len(vals) - 1; i >= 0; i-- {
		head = &ListNode{Val: vals[i], Next: head}
	}
	return head
}

func show(hands []*ListNode) {
	if hands == nil {
		fmt.Println("no hands")
		return
	}
	for i, h := range hands {
		fmt.Printf("hand %d:", i)
		for ; h != nil; h = h.Next {
			fmt.Print(" ", h.Val)
		}
		fmt.Println()
	}
}
```

And its output:

```console
$ go run . | cat -e
hand 0: 1 4 7$
hand 1: 2 5$
hand 2: 3 6$
hand 0: 10$
hand 1: 20$
hand 2:$
hand 3:$
hand 0: 5 6 7$
hand 0:$
hand 1:$
no hands$
```

## crossover

### Instructions

Write a function that takes two doubly linked lists, `a` and `b`, and two `int` values, `i` and `j`, and returns the new heads of `a` and `b`, in that order.

- Each list is a chain of genes, and `Val` is a letter.
- Cut `a` after its first `i` nodes and `b` after its first `j` nodes, then swap the two tails.
- If `i` is `0`, the whole of `a` is its tail. If `i` is at least the length of `a`, its tail is empty. The same goes for `j` and `b`.
- After the swap every `Prev` pointer must be correct, and each head's `Prev` must be `nil`.
- Do not create new nodes.
- Each list has from `0` to `10000` nodes, and `i` and `j` are from `0` to `20000`.

### Allowed structure

You are allowed to use the following structure. Declare it in your solution file and use it as is:

```go
type ListNode struct {
	Val  byte
	Prev *ListNode
	Next *ListNode
}
```

### Expected function

```go
func Crossover(a, b *ListNode, i, j int) (*ListNode, *ListNode) {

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
	a, b := Crossover(buildList("AAAA"), buildList("bbbbb"), 2, 1)
	fmt.Println(show(a), show(b))
	a, b = Crossover(buildList("ABC"), buildList("xyz"), 0, 3)
	fmt.Println(show(a), show(b))
	a, b = Crossover(buildList("ABC"), buildList("xy"), 10, 1)
	fmt.Println(show(a), show(b))
	a, b = Crossover(nil, buildList("xy"), 0, 1)
	fmt.Println(show(a), show(b))
	a, b = Crossover(buildList("Q"), nil, 1, 0)
	fmt.Println(show(a), show(b))
}

func buildList(s string) *ListNode {
	var head, tail *ListNode
	for i := 0; i < len(s); i++ {
		n := &ListNode{Val: s[i], Prev: tail}
		if tail == nil {
			head = n
		} else {
			tail.Next = n
		}
		tail = n
	}
	return head
}

func show(h *ListNode) string {
	fwd, back := "", ""
	var last *ListNode
	for ; h != nil; h = h.Next {
		fwd += string(h.Val)
		last = h
	}
	for ; last != nil; last = last.Prev {
		back += string(last.Val)
	}
	return fmt.Sprintf("%q (back %q)", fwd, back)
}
```

And its output:

```console
$ go run . | cat -e
"AAbbbb" (back "bbbbAA") "bAA" (back "AAb")$
"" (back "") "xyzABC" (back "CBAzyx")$
"ABCy" (back "yCBA") "x" (back "x")$
"y" (back "y") "x" (back "x")$
"Q" (back "Q") "" (back "")$
```

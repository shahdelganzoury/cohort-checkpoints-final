## copyrandomlist

### Instructions

Write a function that takes the `head` of a list whose nodes have `Next` and `Random` pointers, and returns a deep copy as a `*ListNode`.

- `Random` may point to any node in the list, or be `nil`.
- The copy is brand-new nodes with the same values. Its `Next` and `Random` pointers form the same shape and point only to nodes in the copy, never to the original.
- Values may repeat, so match nodes by identity, not by value.
- The original list must be unchanged when the function returns.
- An empty list returns `nil`.
- The number of nodes is from `0` to `1000`, and each `Val` is from `-10000` to `10000`.

### Allowed structure

You are allowed to use the following structure. Declare it in your solution file and use it as is:

```go
type ListNode struct {
	Val    int
	Next   *ListNode
	Random *ListNode
}
```

### Expected function

```go
func CopyRandomList(head *ListNode) *ListNode {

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
	tests := [][][2]int{
		{{7, -1}, {13, 0}, {11, 4}, {10, 2}, {1, 0}},
		{{1, 1}, {2, 1}},
		{{3, -1}, {3, 0}, {3, -1}},
		{{5, 0}},
		{},
	}
	for _, t := range tests {
		orig := buildList(t)
		before := encode(orig)
		cp := CopyRandomList(orig)
		fmt.Println(encode(cp), encode(orig) == before, shares(orig, cp))
	}
}

// buildList takes [value, index of Random or -1] pairs.
func buildList(spec [][2]int) *ListNode {
	nodes := make([]*ListNode, len(spec))
	for i := range spec {
		nodes[i] = &ListNode{Val: spec[i][0]}
		if i > 0 {
			nodes[i-1].Next = nodes[i]
		}
	}
	for i, s := range spec {
		if s[1] >= 0 {
			nodes[i].Random = nodes[s[1]]
		}
	}
	if len(nodes) == 0 {
		return nil
	}
	return nodes[0]
}

func encode(head *ListNode) string {
	index := map[*ListNode]int{}
	i := 0
	for c := head; c != nil; c = c.Next {
		index[c] = i
		i++
	}
	s := "["
	for c := head; c != nil; c = c.Next {
		r := "null"
		if c.Random != nil {
			r = fmt.Sprint(index[c.Random])
		}
		s += fmt.Sprintf("[%d,%s]", c.Val, r)
	}
	return s + "]"
}

func shares(a, b *ListNode) bool {
	seen := map[*ListNode]bool{}
	for c := a; c != nil; c = c.Next {
		seen[c] = true
	}
	for c := b; c != nil; c = c.Next {
		if seen[c] || (c.Random != nil && seen[c.Random]) {
			return true
		}
	}
	return false
}
```

And its output:

```console
$ go run . | cat -e
[[7,null][13,0][11,4][10,2][1,0]] true false$
[[1,1][2,1]] true false$
[[3,null][3,0][3,null]] true false$
[[5,0]] true false$
[] true false$
```

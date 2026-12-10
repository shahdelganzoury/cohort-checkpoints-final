## intervallist

### Instructions

Write a function that takes the `head` of a list of closed intervals and a new interval `[start, end]`, and returns the head after that interval has been added.

- Each node holds `[Start, End]`. The list is sorted by `Start`, and no two of its intervals overlap.
- Merge every interval the new one overlaps, including intervals that only touch. `[1, 3]` and `[3, 5]` become `[1, 5]`. `[1, 2]` and `[3, 4]` stay apart.
- One new interval can swallow many existing ones.
- Create at most one new node per call, and unlink the nodes you merge away.
- If `start` is greater than `end`, return the list unchanged.
- An empty list becomes a single node holding the new interval.
- The number of nodes is from `0` to `10000`. `start` and `end` are from `-1000000000` to `1000000000`.

### Allowed structure

You are allowed to use the following structure. Declare it in your solution file and use it as is:

```go
type ListNode struct {
	Start int
	End   int
	Next  *ListNode
}
```

### Expected function

```go
func AddInterval(head *ListNode, start, end int) *ListNode {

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
	var list *ListNode
	steps := [][2]int{{10, 12}, {1, 3}, {5, 6}, {3, 4}, {8, 9}, {7, 7}, {2, 11}, {20, 25}, {13, 13}, {9, 1}}
	for _, s := range steps {
		list = AddInterval(list, s[0], s[1])
		fmt.Printf("add [%d,%d]: ", s[0], s[1])
		show(list)
	}
	show(AddInterval(nil, 4, 4))
}

func show(h *ListNode) {
	for ; h != nil; h = h.Next {
		fmt.Printf("[%d,%d] -> ", h.Start, h.End)
	}
	fmt.Println("nil")
}
```

And its output:

```console
$ go run . | cat -e
add [10,12]: [10,12] -> nil$
add [1,3]: [1,3] -> [10,12] -> nil$
add [5,6]: [1,3] -> [5,6] -> [10,12] -> nil$
add [3,4]: [1,4] -> [5,6] -> [10,12] -> nil$
add [8,9]: [1,4] -> [5,6] -> [8,9] -> [10,12] -> nil$
add [7,7]: [1,4] -> [5,6] -> [7,7] -> [8,9] -> [10,12] -> nil$
add [2,11]: [1,12] -> nil$
add [20,25]: [1,12] -> [20,25] -> nil$
add [13,13]: [1,12] -> [13,13] -> [20,25] -> nil$
add [9,1]: [1,12] -> [13,13] -> [20,25] -> nil$
[4,4] -> nil$
```

## multiplypolynomials

### Instructions

Write a function that takes two polynomials, `a` and `b`, and returns their product as a new list.

- A polynomial is a linked list of terms sorted by `Exp` in descending order, with no duplicate exponents and no zero coefficients.
- Each term is `(Coef, Exp)`.
- Terms whose coefficients cancel to `0` must not appear.
- If either input is `nil`, the product is zero and the function returns `nil`.
- Do not modify the input lists.
- Each polynomial has at most `200` terms. `Exp` is from `0` to `5000`, and the absolute value of `Coef` is from `1` to `100`.

### Allowed structure

You are allowed to use the following structure. Declare it in your solution file and use it as is:

```go
type ListNode struct {
	Coef int
	Exp  int
	Next *ListNode
}
```

### Expected function

```go
func MultiplyPoly(a, b *ListNode) *ListNode {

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
	a := buildPoly(2, 2, 3, 0)
	b := buildPoly(1, 1, 1, 0)
	fmt.Println(show(MultiplyPoly(a, b)))
	fmt.Println(show(a), show(b))
	fmt.Println(show(MultiplyPoly(buildPoly(1, 1, 1, 0), buildPoly(1, 1, -1, 0))))
	fmt.Println(show(MultiplyPoly(nil, buildPoly(5, 3))))
	fmt.Println(show(MultiplyPoly(buildPoly(3, 5000), buildPoly(-2, 5000, 4, 0))))
	fmt.Println(show(MultiplyPoly(buildPoly(7, 0), buildPoly(-1, 0))))
	fmt.Println(show(MultiplyPoly(buildPoly(1, 2, 1, 1), buildPoly(1, 1, -1, 0))))
}

// buildPoly takes coef, exp pairs in descending exponent order.
func buildPoly(pairs ...int) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for i := 0; i+1 < len(pairs); i += 2 {
		tail.Next = &ListNode{Coef: pairs[i], Exp: pairs[i+1]}
		tail = tail.Next
	}
	return dummy.Next
}

func show(p *ListNode) string {
	if p == nil {
		return "nil"
	}
	s := "["
	for ; p != nil; p = p.Next {
		s += fmt.Sprintf("(%d,%d)", p.Coef, p.Exp)
	}
	return s + "]"
}
```

And its output:

```console
$ go run . | cat -e
[(2,3)(2,2)(3,1)(3,0)]$
[(2,2)(3,0)] [(1,1)(1,0)]$
[(1,2)(-1,0)]$
nil$
[(-6,10000)(12,5000)]$
[(-7,0)]$
[(1,3)(-1,1)]$
```

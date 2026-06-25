package main

import "fmt"

type Node struct {
	Value int
	Next  *Node
}

func (n *Node) String() string {
	if n == nil {
		return "nil"
	}
	return fmt.Sprintf("%d -> %s", n.Value, n.Next.String())
}

func buildList(vals ...int) *Node {
	if len(vals) == 0 {
		return nil
	}
	head := &Node{Value: vals[0]}
	cur := head
	for _, v := range vals[1:] {
		cur.Next = &Node{Value: v}
		cur = cur.Next
	}
	return head
}

type Tree struct {
	Val         int
	Left, Right *Tree
}

func (t *Tree) Insert(v int) *Tree {
	if t == nil {
		return &Tree{Val: v}
	}
	if v < t.Val {
		t.Left = t.Left.Insert(v)
	} else if v > t.Val {
		t.Right = t.Right.Insert(v)
	}
	return t
}

func (t *Tree) Contains(v int) bool {
	if t == nil {
		return false
	}
	if v == t.Val {
		return true
	}
	if v < t.Val {
		return t.Left.Contains(v)
	}
	return t.Right.Contains(v)
}

func main() {
	// nil pointer
	var p *int
	fmt.Println("p:", p)
	fmt.Println("p==nil:", p == nil)

	// nil interface
	var s fmt.Stringer
	fmt.Println("s:", s)
	fmt.Println("s==nil:", s == nil)

	// Nil-safe linked list
	list := buildList(1, 2, 3, 4, 5)
	fmt.Println("list:", list)

	// Nil receiver methods work on *Node
	var empty *Node
	fmt.Println("empty:", empty)

	// Binary tree with nil
	var root *Tree
	for _, v := range []int{5, 3, 7, 1, 4, 6, 8} {
		root = root.Insert(v)
	}
	fmt.Println("contains 4:", root.Contains(4))
	fmt.Println("contains 9:", root.Contains(9))

	// nil map vs empty map
	var nilMap map[string]int
	emptyMap := make(map[string]int)
	fmt.Println("nilMap==nil:", nilMap == nil)
	fmt.Println("emptyMap==nil:", emptyMap == nil)
	fmt.Println("read nil map:", nilMap["key"]) // safe, returns zero
}

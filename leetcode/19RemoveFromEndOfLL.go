//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func removeNthFromEnd(head *ListNode, n int) *ListNode {
	var copy *ListNode = &ListNode{-1, head}
	var slow, fast *ListNode = copy, copy

	for range n {
		fast = fast.Next
	}

	for fast.Next != nil {
		slow = slow.Next
		fast = fast.Next
	}
	slow.Next = slow.Next.Next

	return copy.Next
}

func main() {
	var head *ListNode = &ListNode{1, &ListNode{2, &ListNode{3, &ListNode{4, &ListNode{5, nil}}}}}
	head = removeNthFromEnd(head, 2)

	var out *bufio.Writer = bufio.NewWriter(os.Stdout)
	defer out.Flush()

	for head != nil {
		fmt.Fprintf(out, "%d\t", head.Val)
		head = head.Next
	}
	fmt.Fprint(out, "\n")
}

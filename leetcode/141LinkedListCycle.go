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

func hasCycle(head *ListNode) bool {
	var (
		slow *ListNode = head
		fast *ListNode = head
	)
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next

		if slow == fast {
			return true
		}
	}
	return false
}

func main() {
	var (
		head *ListNode = &ListNode{1, &ListNode{2, nil}}
		end  *ListNode = &ListNode{3, head}
	)
	head.Next.Next = end
	var out *bufio.Writer = bufio.NewWriter(os.Stdout)
	defer out.Flush()

	fmt.Fprintf(out, "%v\n", hasCycle(head))
}

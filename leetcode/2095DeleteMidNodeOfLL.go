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

func deleteMiddle(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return nil
	}

	var (
		slow *ListNode = head
		fast *ListNode = head
		prev *ListNode = nil
	)
	for fast != nil && fast.Next != nil {
		prev = slow
		slow = slow.Next
		fast = fast.Next.Next
	}

	prev.Next = slow.Next
	return head
}

func main() {
	var head *ListNode = &ListNode{1, &ListNode{2, &ListNode{3, &ListNode{4, &ListNode{5, nil}}}}}
	head = deleteMiddle(head)
	var out *bufio.Writer = bufio.NewWriter(os.Stdout)
	defer out.Flush()

	for head != nil {
		fmt.Fprintf(out, "%d\t", head.Val)
		head = head.Next
	}

	head = &ListNode{1, nil}
	head = deleteMiddle(head)

	if head == nil {
		fmt.Fprintln(out, "head is nil")
	}

	for head != nil {
		fmt.Fprintf(out, "%d\t", head.Val)
		head = head.Next
	}
}

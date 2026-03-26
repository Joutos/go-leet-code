package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func main() {
	l1 := &ListNode{2, &ListNode{4, &ListNode{3, nil}}}
	l2 := &ListNode{5, &ListNode{6, &ListNode{4, nil}}}

	result := addTwoNumbers(l1, l2)
	fmt.Println(result)
}

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	init := &ListNode{}
	atual := init
	carry := 0
	for l1 != nil || l2 != nil || carry != 0 {
		soma := carry
		if l1 != nil {
			soma += l1.Val
			l1 = l1.Next
		}
		if l2 != nil {
			soma += l2.Val
			l2 = l2.Next
		}
		carry = soma / 10
		atual.Next = &ListNode{Val: soma % 10}
		atual = atual.Next
	}
	return init.Next
}

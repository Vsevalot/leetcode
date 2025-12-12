package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseKGroup(head *ListNode, k int) *ListNode {
	virtualHead := &ListNode{Next: head}
	currentNode := head
	beforeGroup := virtualHead

	prevNode := beforeGroup
	nextNode := currentNode

	for {
		for range k {
			if currentNode == nil {
				return virtualHead.Next
			}
			nextNode = currentNode.Next
			currentNode.Next = prevNode
			prevNode = currentNode
			currentNode = nextNode
		}
		groupEnd := beforeGroup.Next

		beforeGroup.Next.Next = currentNode
		beforeGroup.Next = prevNode
		beforeGroup = groupEnd
		prevNode = beforeGroup
	}
}

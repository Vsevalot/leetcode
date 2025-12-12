package main

import "fmt"

/**
 * Definition for singly-linked list.
 */

type ListNode struct {
	Val  int
	Next *ListNode
}

func removeElement(slice []int, index int) []int {
	return append(slice[:index], slice[index+1:]...)
}

func mergeKLists(lists []*ListNode) *ListNode {
	dummyNode := ListNode{}
	currentNode := &dummyNode
	minNodeIndex := -1

	for {
		minNodeIndex = -1
		for i, node := range lists {
			if node == nil {
				continue
			}

			if minNodeIndex == -1 {
				minNodeIndex = i
				continue
			}
			if node.Val < lists[minNodeIndex].Val {
				minNodeIndex = i
			}
		}

		if minNodeIndex == -1 {
			return dummyNode.Next
		}

		currentNode.Next = lists[minNodeIndex]
		currentNode = lists[minNodeIndex]

		lists[minNodeIndex] = lists[minNodeIndex].Next
		if lists[minNodeIndex] == nil {
			lists = append(lists[:minNodeIndex], lists[minNodeIndex+1:]...)
		}
	}
}

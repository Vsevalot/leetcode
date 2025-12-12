package main

import (
	"fmt"
)

type Node struct {
	prev  *Node
	next  *Node
	key   int
	value int
}

type LRUCache struct {
	capacity int
	first    *Node
	last     *Node
	nodeMap  map[int]*Node
}

func Constructor(capacity int) LRUCache {
	first := &Node{}
	last := &Node{}
	first.next = last
	last.prev = first
	return LRUCache{capacity, first, last, make(map[int]*Node, 0)}
}

func (this *LRUCache) Debug(opeartion string) {
	fmt.Printf("%s:\n", opeartion)
	node := this.first.next
	for {
		if node == this.last {
			break
		}
		key := node.key
		prev := "first"
		if node.prev != this.first {
			prev = fmt.Sprintf("%d", &node.prev)
		}
		next := "last"
		if node.next != this.last {
			next = fmt.Sprintf("%d", &node.next)
		}
		fmt.Printf("{p:%v, n:%v, k:%d, v:%v}\n", prev, next, key, node.value)
		node = node.next
	}
	fmt.Printf("\n\n")
}

func (this *LRUCache) Get(key int) int {
	node, exists := this.nodeMap[key]
	if !exists {
		return -1
	}

	newNode := &Node{this.first, this.first.next, key, node.value}
	this.nodeMap[key] = newNode
	this.first.next.prev = newNode
	this.first.next = newNode

	node.prev.next = node.next
	node.next.prev = node.prev

	return node.value
}

func (this *LRUCache) Put(key int, value int) {
	node, exists := this.nodeMap[key]
	if exists {
		node.prev.next = node.next
		node.next.prev = node.prev
		delete(this.nodeMap, node.key)
	}
	if len(this.nodeMap) >= this.capacity {
		toDelete, _ := this.nodeMap[this.last.prev.key]
		this.last.prev = toDelete.prev
		toDelete.prev.next = this.last
		delete(this.nodeMap, toDelete.key)
	}

	newNode := &Node{this.first, this.first.next, key, value}
	this.nodeMap[key] = newNode
	this.first.next.prev = newNode
	this.first.next = newNode
}

func main() {
	lRUCache := Constructor(2)
	fmt.Printf("%v", lRUCache.Get(2))
	lRUCache.Debug("Get(2)")
	lRUCache.Put(2, 6)
	lRUCache.Debug("Put(2, 6)")
	fmt.Printf("%v", lRUCache.Get(1))
	lRUCache.Debug("Get(1)")
	lRUCache.Put(1, 5)
	lRUCache.Debug("Put(1, 5)")
	lRUCache.Put(1, 2)
	lRUCache.Debug("Put(1, 2)")
	fmt.Printf("%v", lRUCache.Get(1))
	lRUCache.Debug("Get(1)")
	fmt.Printf("%v", lRUCache.Get(2))
	lRUCache.Debug("Get(2)")
}

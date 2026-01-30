package main

import "fmt"

type Node struct {
	value int
	next  *Node
}

type LinkedList struct {
	head *Node
}

func (ll *LinkedList) printList() {
	current := ll.head
	for current != nil {
		fmt.Print(*current)
		if current.next != nil {
			fmt.Print(" -> ")
		}
		current = current.next
	}
}

func (ll *LinkedList) insertAtBack(value int) {
	newNode := &Node{value: value, next: nil}
	if ll.head == nil {
		ll.head = newNode
		return
	}

	current := ll.head
	for current.next != nil {
		current = current.next
	}

	current.next = newNode
}

func main() {
	numbers := LinkedList{head: &Node{value: 1, next: nil}}
}

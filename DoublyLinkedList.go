package main

import (
	"errors"
	"fmt"
)

type Node struct {
	previous *Node
	value    int
	next     *Node
}

type DoublyLinkedList struct {
	head *Node
	tail *Node
}

func (dl *DoublyLinkedList) InsertAtBack(value int) {
	newNode := &Node{value: value, next: nil, previous: nil}
	if dl.head == nil {
		dl.head = newNode

		dl.tail = newNode
		return
	} else {
		newNode.previous = dl.tail
		dl.tail.next = newNode
		dl.tail = newNode
	}
}

func (dl *DoublyLinkedList) InsertAtStart(value int) {
	newNode := &Node{value: value, next: nil, previous: nil}

	if dl.head == nil {
		dl.head = newNode
		dl.tail = newNode
		return
	} else {
		newNode.next = dl.head
		dl.head.previous = newNode
		dl.head = newNode
	}
}

func (dl *DoublyLinkedList) Print() error {
	if dl.head == nil {
		return errors.New("Empty List!!!")
	}
	current := dl.head
	for current != nil {
		fmt.Print(*current)
		if current.next != nil {
			fmt.Print(" <-> ")
		}
		current = current.next
	}
	fmt.Println()
	return nil
}

func (dl *DoublyLinkedList) Delete(value int) error {
	current := dl.head

	if current == nil {
		return errors.New("list is empty")
	}

	for current != nil {
		if current.value == value {
			if current.previous == nil {
				dl.head = current.next
				if dl.head != nil {
					dl.head.previous = nil
				} else {
					dl.tail = nil
				}
			} else {
				current.previous.next = current.next

				if current.next != nil {
					current.next.previous = current.previous
				} else {
					dl.tail = current.previous
				}
			}
			return nil
		}
		current = current.next
	}
	return errors.New("Value not found in list")
}

func main() {
	_list := DoublyLinkedList{}
	_list.InsertAtBack(4)

	_list.Delete(4)
	_list.Print()
}

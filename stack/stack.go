package main

import (
	"fmt"
)

/*
Create a Stack struct that holds a slice of integers.

Requirements: Implement three methods:
	- push: add element to top of stack
	- pop: remove and return top element of stack
	- peek: return top element without removing it

	Some utility
	- size(): return number of elements in stack
	- isEmpty(): return true if stack is empty, false otherwise
	- clear(): remove all elements from stack

The Challenge: Use a pointer receiver (func (s *Stack) ...) so that your methods actually modify the underlying slice. Handle the "Empty Stack" case by returning a custom error.
*/

type IStack interface {
	Push(value int)
	Pop() (int, error)
	Peek() (int, error)
}

type Stack struct {
	elements []int
	capacity int
}

var _ IStack = (*Stack)(nil)

// Constructor
func NewStack(capacity int) *Stack {
	return &Stack{elements: make([]int, 0, capacity), capacity: capacity}
}

// Utility Methods
func (s Stack) GetSize() int  { return len(s.elements) } // len() is O(1) in Go
func (s Stack) IsEmpty() bool { return s.GetSize() == 0 }
func (s *Stack) Clear() {
	s.elements = make([]int, 0, s.capacity)
}

// Core Methods
func (s *Stack) Push(value int) {
	s.elements = append(s.elements, value)
}

func (s *Stack) Pop() (int, error) {
	if s.IsEmpty() {
		return 0, fmt.Errorf("stack is empty")
	}
	topIndex := s.GetSize() - 1
	topElement := s.elements[topIndex]
	s.elements = s.elements[:topIndex]
	return topElement, nil
}

func (s *Stack) Peek() (int, error) {
	if s.IsEmpty() {
		return 0, fmt.Errorf("stack is empty")
	}
	topIndex := s.GetSize() - 1
	return s.elements[topIndex], nil
}

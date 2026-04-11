package main

type IQueue interface {
	Enqueue(value int)
	Dequeue() (int, error)
	Peek() (int, error)
	Front() (int, error)
}

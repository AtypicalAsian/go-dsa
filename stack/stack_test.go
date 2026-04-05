package main

import "testing"

func TestPush(t *testing.T) {
	s := &Stack{}
	s.Push(10)
	s.Push(20)

	if s.GetSize() != 2 {
		t.Errorf("expected size 2, got %d", s.GetSize())
	}
}

func TestPop(t *testing.T) {
	s := &Stack{}
	s.Push(10)
	s.Push(20)

	val, err := s.Pop()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 20 {
		t.Errorf("expected 20, got %d", val)
	}
}

func TestPopEmptyStack(t *testing.T) {
	s := &Stack{}

	_, err := s.Pop()
	if err == nil {
		t.Error("expected an error when popping empty stack, got nil")
	}
}

func TestPeek(t *testing.T) {
	s := &Stack{}
	s.Push(42)

	val, err := s.Peek()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 42 {
		t.Errorf("expected 42, got %d", val)
	}
	if s.GetSize() != 1 {
		t.Error("peek should not remove the element")
	}
}

func TestClear(t *testing.T) {
	s := &Stack{}
	s.Push(1)
	s.Push(2)
	s.Clear()

	if !s.IsEmpty() {
		t.Error("expected stack to be empty after clear")
	}
}

package skiplist

import (
	"slices"
	"testing"
)

func TestPutAndOrder(t *testing.T) {
	s := New[int, string]()
	s.Put(3, "c")
	s.Put(1, "a")
	s.Put(2, "b")

	var keys []int
	for n := s.head.next[0]; n != nil; n = n.next[0] {
		keys = append(keys, n.key)
	}
	if !slices.Equal(keys, []int{1, 2, 3}) {
		t.Fatalf("keys = %v, want [1 2 3]", keys)
	}
	if s.length != 3 {
		t.Fatalf("length = %d, want 3", s.length)
	}
}


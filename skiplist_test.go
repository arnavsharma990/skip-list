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

func TestGet(t *testing.T) {
	s := New[int, string]()
	s.Put(1, "a")
	s.Put(2, "b")

	if v, ok := s.Get(2); !ok || v != "b" {
		t.Fatalf("Get(2) = %q, %v", v, ok)
	}
	if _, ok := s.Get(9); ok {
		t.Fatal("Get(9) found a missing key")
	}
}

func TestDelete(t *testing.T) {
	s := New[int, string]()
	s.Put(1, "a")
	s.Put(2, "b")

	if v, ok := s.Delete(2); !ok || v != "b" {
		t.Fatalf("Delete(2) = %q, %v", v, ok)
	}
	if _, ok := s.Get(2); ok {
		t.Fatal("deleted key is still present")
	}
	if _, ok := s.Delete(2); ok {
		t.Fatal("second delete reported a removal")
	}
}

func TestLen(t *testing.T) {
	s := New[int, int]()
	for i := 0; i < 50; i++ {
		s.Put(i, i)
	}
	s.Delete(0)
	s.Delete(1)

	if got := s.Len(); got != 48 {
		t.Fatalf("Len() = %d, want 48", got)
	}
}

func TestOptions(t *testing.T) {
	s := New[int, int](WithMaxLevel(2), WithProbability(0.5), WithSeed(7))
	for i := 0; i < 100; i++ {
		s.Put(i, i*10)
	}
	for i := 0; i < 100; i++ {
		if v, ok := s.Get(i); !ok || v != i*10 {
			t.Fatalf("Get(%d) = %d, %v", i, v, ok)
		}
	}
}

func TestIterator(t *testing.T) {
	s := New[int, string]()
	for _, key := range []int{5, 1, 4, 2, 3} {
		s.Put(key, "v")
	}

	var keys []int
	it := s.Iterator()
	for it.Next() {
		keys = append(keys, it.Key())
	}
	if !slices.Equal(keys, []int{1, 2, 3, 4, 5}) {
		t.Fatalf("iterator order = %v", keys)
	}
}

func TestRange(t *testing.T) {
	s := New[int, int]()
	for i := 0; i < 10; i++ {
		s.Put(i, i*i)
	}

	got := s.Range(3, 5)
	if len(got) != 3 || got[0].Key != 3 || got[2].Value != 25 {
		t.Fatalf("Range(3, 5) = %v", got)
	}
	if got := s.Range(20, 30); len(got) != 0 {
		t.Fatalf("Range(20, 30) = %v, want empty", got)
	}
}

func TestMaxLevelCap(t *testing.T) {
	s := New[int, int](WithMaxLevel(1), WithProbability(1))
	s.Put(1, 1)

	if s.level != 1 {
		t.Fatalf("level = %d, want 1", s.level)
	}
}

func TestContains(t *testing.T) {
	s := New[string, int]()
	s.Put("x", 1)

	if !s.Contains("x") || s.Contains("y") {
		t.Fatal("Contains returned the wrong answer")
	}
}

func BenchmarkPut(b *testing.B) {
	s := New[int, int]()
	for i := 0; i < b.N; i++ {
		s.Put(i, i)
	}
}

func BenchmarkGet(b *testing.B) {
	s := New[int, int]()
	for i := 0; i < 10_000; i++ {
		s.Put(i, i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Get(i % 10_000)
	}
}

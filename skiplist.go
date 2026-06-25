// Package skiplist implements an ordered map as a probabilistic skip list.
package skiplist

import (
	"cmp"
	"math/rand"
)

// node holds one entry and its tower of forward links. next[0] is the level-0
// successor, next[i] skips over 2^i-ish entries on average.
type node[K cmp.Ordered, V any] struct {
	key   K
	value V
	next  []*node[K, V]
}

const (
	defaultMaxLevel    = 16
	defaultProbability = 0.25
)

// Option configures a SkipList.
type Option func(*settings)

type settings struct {
	maxLevel    int
	probability float64
	seed        int64
}

// WithMaxLevel caps the tower height.
func WithMaxLevel(level int) Option {
	return func(s *settings) { s.maxLevel = level }
}

// WithProbability sets the promotion chance per level.
func WithProbability(p float64) Option {
	return func(s *settings) { s.probability = p }
}

// WithSeed makes level promotion deterministic.
func WithSeed(seed int64) Option {
	return func(s *settings) { s.seed = seed }
}

// SkipList is an ordered map backed by a probabilistic skip list.
type SkipList[K cmp.Ordered, V any] struct {
	head     *node[K, V]
	level    int
	length   int
	maxLevel int
	prob     float64
	rnd      *rand.Rand
}

// New returns an empty skip list.
func New[K cmp.Ordered, V any](opts ...Option) *SkipList[K, V] {
	cfg := settings{maxLevel: defaultMaxLevel, probability: defaultProbability, seed: 1}
	for _, opt := range opts {
		opt(&cfg)
	}
	return &SkipList[K, V]{
		head:     &node[K, V]{next: make([]*node[K, V], cfg.maxLevel)},
		level:    1,
		maxLevel: cfg.maxLevel,
		prob:     cfg.probability,
		rnd:      rand.New(rand.NewSource(cfg.seed)),
	}
}

// findPrev returns, for every level, the last node whose key is < key.
func (s *SkipList[K, V]) findPrev(key K) []*node[K, V] {
	prev := make([]*node[K, V], s.maxLevel)
	x := s.head
	for i := s.level - 1; i >= 0; i-- {
		for x.next[i] != nil && x.next[i].key < key {
			x = x.next[i]
		}
		prev[i] = x
	}
	for i := s.level; i < s.maxLevel; i++ {
		prev[i] = s.head
	}
	return prev
}

// randomLevel promotes with probability p up to the tower height.
func (s *SkipList[K, V]) randomLevel() int {
	level := 1
	for level < s.maxLevel && s.rnd.Float64() < s.prob {
		level++
	}
	return level
}

// Put inserts or replaces key, returning the previous value and whether it
// was replaced.
func (s *SkipList[K, V]) Put(key K, value V) (V, bool) {
	prev := s.findPrev(key)
	if candidate := prev[0].next[0]; candidate != nil && candidate.key == key {
		old := candidate.value
		candidate.value = value
		return old, true
	}

	level := s.randomLevel()
	if level > s.level {
		s.level = level
	}

	n := &node[K, V]{key: key, value: value, next: make([]*node[K, V], level)}
	for i := 0; i < level; i++ {
		n.next[i] = prev[i].next[i]
		prev[i].next[i] = n
	}
	s.length++

	var zero V
	return zero, false
}

// Get returns the value stored for key.
func (s *SkipList[K, V]) Get(key K) (V, bool) {
	x := s.head
	for i := s.level - 1; i >= 0; i-- {
		for x.next[i] != nil && x.next[i].key < key {
			x = x.next[i]
		}
	}
	if candidate := x.next[0]; candidate != nil && candidate.key == key {
		return candidate.value, true
	}
	var zero V
	return zero, false
}

// Delete removes key and returns its value when present.
func (s *SkipList[K, V]) Delete(key K) (V, bool) {
	prev := s.findPrev(key)
	target := prev[0].next[0]
	if target == nil || target.key != key {
		var zero V
		return zero, false
	}

	for i := 0; i < len(target.next); i++ {
		prev[i].next[i] = target.next[i]
	}
	for s.level > 1 && s.head.next[s.level-1] == nil {
		s.level--
	}
	s.length--
	return target.value, true
}

// Len reports the number of stored entries.
func (s *SkipList[K, V]) Len() int {
	return s.length
}

// Iterator walks entries in key order.
type Iterator[K cmp.Ordered, V any] struct {
	current *node[K, V]
}

// Iterator returns an iterator positioned before the first entry.
func (s *SkipList[K, V]) Iterator() *Iterator[K, V] {
	return &Iterator[K, V]{current: s.head}
}

// Next advances to the next entry, reporting whether one exists.
func (it *Iterator[K, V]) Next() bool {
	if it.current == nil {
		return false
	}
	it.current = it.current.next[0]
	return it.current != nil
}

// Key returns the current key.
func (it *Iterator[K, V]) Key() K {
	return it.current.key
}

// Value returns the current value.
func (it *Iterator[K, V]) Value() V {
	return it.current.value
}

// Pair is one key/value entry.
type Pair[K cmp.Ordered, V any] struct {
	Key   K
	Value V
}

// Range returns the entries with from <= key <= to in order.
func (s *SkipList[K, V]) Range(from, to K) []Pair[K, V] {
	var out []Pair[K, V]
	for it := s.Iterator(); it.Next(); {
		if it.Key() < from {
			continue
		}
		if it.Key() > to {
			break
		}
		out = append(out, Pair[K, V]{Key: it.Key(), Value: it.Value()})
	}
	return out
}

// Contains reports whether key is present.
func (s *SkipList[K, V]) Contains(key K) bool {
	_, ok := s.Get(key)
	return ok
}
